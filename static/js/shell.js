/* ==========================================================================
   SPIDER-BOT v5 — admin shell
   Single source of truth for navigation (labels, icons, groups, badges).
   Call renderShell('page-key') synchronously at the top of <body>; it writes
   the sidebar, the mobile tab bar and the nav sheet, so every page stays
   consistent and a menu change happens in exactly one place.

   Terminology follows international security-tooling convention (Kali Linux
   style): the English technical term is the canonical name, the Thai label is
   the local explanation. Route paths are unchanged.
   ========================================================================== */

(function () {
  'use strict';

  var ICONS = {
    dashboard: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
    campaigns: '<circle cx="12" cy="12" r="8"/><circle cx="12" cy="12" r="3"/><path d="M12 2v3M12 19v3M2 12h3M19 12h3"/>',
    templates: '<rect x="4" y="3" width="16" height="18" rx="2"/><path d="M8 8h8M8 12h8M8 16h5"/>',
    abtest: '<path d="M9 3h6M10 3v6.5L4.5 19A2 2 0 0 0 6.2 22h11.6a2 2 0 0 0 1.7-3L14 9.5V3"/><path d="M7.5 15h9"/>',
    zeroclick: '<path d="M5 3l7 16 2.5-6.5L21 10 5 3z"/><path d="M14.5 14.5L19 19"/>',
    devices: '<path d="M12 21s7-5.5 7-11a7 7 0 1 0-14 0c0 5.5 7 11 7 11z"/><circle cx="12" cy="10" r="2.5"/>',
    analytics: '<path d="M4 20V10M10 20V4M16 20v-7M22 20H2"/>',
    media: '<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="9" cy="10" r="1.6"/><path d="M4 18l5-5 3 3 4-4 4 4"/>',
    webhooks: '<path d="M10 13a5 5 0 0 0 7.5.5l2-2a5 5 0 0 0-7-7l-1.5 1.5"/><path d="M14 11a5 5 0 0 0-7.5-.5l-2 2a5 5 0 0 0 7 7L13 18"/>',
    users: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20a6.5 6.5 0 0 1 13 0"/><path d="M16 5.2a3.5 3.5 0 0 1 0 6.6M18 14.2a6.5 6.5 0 0 1 3.5 5.8"/>',
    audit: '<path d="M6 2h9l4 4v16H6z"/><path d="M14 2v5h5"/><path d="M9 13h6M9 17h6"/>',
    settings: '<circle cx="12" cy="12" r="3.2"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.7 1.7 0 0 0-1.87-.34 1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09a1.7 1.7 0 0 0-1-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.7 1.7 0 0 0 .34-1.87 1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09a1.7 1.7 0 0 0 1.55-1 1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.7 1.7 0 0 0 1.87.34h.08a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.55 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.7 1.7 0 0 0-.34 1.87v.08a1.7 1.7 0 0 0 1.55 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.51 1z"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    menu: '<path d="M4 7h16M4 12h16M4 17h16"/>',
    check: '<path d="M4 12.5l5.5 5.5L20 6.5"/>',
    check2: '<path d="M2 12.5l5.5 5.5L18 7.5"/><path d="M9 15.5l2 2L22 6"/>',
    warn: '<path d="M12 9v4M12 17h.01"/><path d="M10.3 3.9L1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/>'
  };

  // Canonical menu. key = page id passed to renderShell, href = existing route.
  var NAV = [
    { group: 'ภาพรวม', items: [
      { key: 'dashboard', href: '/admin/dashboard', label: 'แดชบอร์ด', en: 'Dashboard', icon: 'dashboard' }
    ]},
    { group: 'ปฏิบัติการ', items: [
      { key: 'campaigns', href: '/admin/campaigns', label: 'แคมเปญ', en: 'Campaigns', icon: 'campaigns' },
      { key: 'templates', href: '/admin/templates', label: 'เทมเพลต', en: 'Templates', icon: 'templates' },
      { key: 'abtest', href: '/admin/ab-test', label: 'ทดสอบ A/B', en: 'A/B Testing', icon: 'abtest' },
      { key: 'zeroclick', href: '/admin/zero-click', label: 'Zero-Click', en: 'Zero-Click', icon: 'zeroclick' }
    ]},
    { group: 'ติดตาม', items: [
      { key: 'devices', href: '/admin/mobilocate', label: 'ติดตามอุปกรณ์', en: 'Device Tracking', icon: 'devices' }
    ]},
    { group: 'ข้อมูล', items: [
      { key: 'analytics', href: '/admin/analytics', label: 'วิเคราะห์', en: 'Analytics', icon: 'analytics' },
      { key: 'media', href: '/admin/photos', label: 'คลังภาพ', en: 'Media Library', icon: 'media' }
    ]},
    { group: 'เชื่อมต่อ', items: [
      { key: 'webhooks', href: '/admin/webhooks', label: 'Webhooks', en: 'Webhooks', icon: 'webhooks' }
    ]},
    { group: 'จัดการระบบ', items: [
      { key: 'users', href: '/admin/users', label: 'ผู้ใช้', en: 'Users', icon: 'users' },
      { key: 'audit', href: '/admin/audit-log', label: 'บันทึกกิจกรรม', en: 'Audit Log', icon: 'audit' },
      { key: 'settings', href: '/admin/settings', label: 'ตั้งค่า', en: 'Settings', icon: 'settings' }
    ]}
  ];

  // Mobile tab bar: the five most used destinations.
  var TABS = ['dashboard', 'campaigns', 'zeroclick', 'devices', 'menu'];

  function icon(name, size) {
    return '<svg width="' + size + '" height="' + size + '" viewBox="0 0 24 24" fill="none" ' +
      'stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" ' +
      'aria-hidden="true">' + (ICONS[name] || '') + '</svg>';
  }

  function allItems() {
    var out = [];
    NAV.forEach(function (g) { g.items.forEach(function (i) { out.push(i); }); });
    return out;
  }

  function navList(activeKey, withGroups) {
    var html = '';
    NAV.forEach(function (g) {
      if (withGroups) html += '<div class="nav-group">' + g.group + '</div>';
      g.items.forEach(function (i) {
        var active = i.key === activeKey ? ' active' : '';
        html += '<a class="nav-item' + active + '" href="' + i.href + '">' +
          icon(i.icon, 20) + i.label + '</a>';
      });
    });
    return html;
  }

  function brand() {
    return '<div class="brand">' +
      '<svg width="30" height="30" viewBox="0 0 40 40" fill="none" aria-hidden="true">' +
      '<rect width="40" height="40" rx="10" fill="#06c755"/>' +
      '<g stroke="#fff" stroke-width="2.4" stroke-linecap="round" fill="none">' +
      '<path d="M20 8v24M8 20h24M11.5 11.5l17 17M28.5 11.5l-17 17"/></g></svg>' +
      '<div><div class="brand-name">SPIDER-BOT v5</div>' +
      '<div class="brand-sub">แผงควบคุมผู้ดูแลระบบ</div></div></div>';
  }

  function renderShell(activeKey) {
    var sidebar = document.createElement('aside');
    sidebar.className = 'sidebar';
    sidebar.setAttribute('aria-label', 'เมนูหลัก');
    sidebar.innerHTML = brand() + navList(activeKey, true) +
      '<div class="nav-spacer"></div>' +
      '<a class="nav-item" href="/admin/logout">' + icon('check', 20) + 'ออกจากระบบ</a>' +
      '<div class="nav-foot">v5.0 · id-verifyth.com</div>';

    var tabbar = document.createElement('nav');
    tabbar.className = 'bottombar';
    tabbar.setAttribute('aria-label', 'เมนูหลัก (มือถือ)');
    tabbar.innerHTML = '<div class="bb-row">' + TABS.map(function (k) {
      var item = allItems().filter(function (i) { return i.key === k; })[0];
      if (k === 'menu') {
        return '<button class="bb-item" id="bbMenu" type="button">' + icon('menu', 22) + 'เมนู</button>';
      }
      var active = k === activeKey ? ' active' : '';
      return '<a class="bb-item' + active + '" href="' + item.href + '">' + icon(item.icon, 22) + item.label + '</a>';
    }).join('') + '</div>';

    var sheet = document.createElement('div');
    sheet.className = 'navsheet';
    sheet.id = 'navSheet';
    sheet.innerHTML = '<div class="navsheet-panel" role="menu" aria-label="เมนูทั้งหมด">' +
      navList(activeKey, true) + '</div>';

    var anchor = document.body.firstChild;
    document.body.insertBefore(sidebar, anchor);
    document.body.appendChild(tabbar);
    document.body.appendChild(sheet);

    var menuBtn = document.getElementById('bbMenu');
    if (menuBtn) {
      menuBtn.addEventListener('click', function () { sheet.classList.add('open'); });
    }
    sheet.addEventListener('click', function (e) {
      if (e.target === sheet) sheet.classList.remove('open');
    });

    // PWA registration lives in the shell so every page behaves the same.
    if ('serviceWorker' in navigator) {
      navigator.serviceWorker.register('/static/js/service-worker.js').catch(function () {});
    }
  }

  // Shared helpers for page scripts.
  function escapeHtml(s) {
    return String(s == null ? '' : s).replace(/[&<>"']/g, function (ch) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch];
    });
  }

  function fmtNum(n) {
    if (n === null || n === undefined || n === '' || isNaN(n)) return '—';
    return Number(n).toLocaleString('th-TH');
  }

  function fmtTime(s) {
    if (!s) return '—';
    var d = new Date(s);
    if (isNaN(d)) return String(s);
    return d.toLocaleTimeString('th-TH', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  }

  function fmtDate(s) {
    if (!s) return '—';
    var d = new Date(s);
    if (isNaN(d)) return String(s);
    return d.toLocaleDateString('th-TH', { day: '2-digit', month: 'short', year: 'numeric' });
  }

  // API helper: auth is the HttpOnly cookie sent same-origin, so no token
  // juggling in the page scripts.
  function api(path, options) {
    options = options || {};
    return fetch(path, {
      credentials: 'same-origin',
      headers: Object.assign({ 'Content-Type': 'application/json' }, options.headers || {}),
      method: options.method || 'GET',
      body: options.body
    }).then(function (res) {
      return res.json().catch(function () { return {}; }).then(function (body) {
        return { status: res.status, ok: res.ok, body: body };
      });
    });
  }

  function statusPill(status) {
    var map = {
      active: ['pill-active', 'ใช้งาน'],
      pending: ['pill-pending', 'รอตรวจ'],
      expired: ['pill-expired', 'หมดอายุ'],
      deleted: ['pill-deleted', 'ลบแล้ว'],
      paused: ['pill-muted', 'หยุดชั่วคราว'],
      connected: ['pill-active', 'เชื่อมต่อแล้ว'],
      tracking: ['pill-active', 'ติดตามอยู่'],
      disconnected: ['pill-muted', 'ตัดการเชื่อมต่อ']
    };
    var v = map[status] || ['pill-muted', status || 'ไม่ทราบ'];
    return '<span class="pill ' + v[0] + '">' + escapeHtml(v[1]) + '</span>';
  }

  window.SB = {
    renderShell: renderShell,
    icon: icon,
    escapeHtml: escapeHtml,
    fmtNum: fmtNum,
    fmtTime: fmtTime,
    fmtDate: fmtDate,
    api: api,
    statusPill: statusPill,
    NAV: NAV
  };
})();