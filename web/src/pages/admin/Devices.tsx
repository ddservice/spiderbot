import { useQuery } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill } from '../../components/ui';
import { Field, Select, TextInput } from '../../components/forms';
import { api } from '../../lib/api';
import { useEffect, useState } from 'react';

interface Session {
  id: string;
  device_name?: string;
  device_model?: string;
  device_id?: string;
  status?: string;
  current_position?: unknown;
  last_position?: unknown;
}

function positionOf(s: Session): { lat: number; lng: number } | null {
  const raw = s.current_position ?? s.last_position;
  if (!raw) return null;
  let obj: Record<string, unknown> = {};
  if (typeof raw === 'string') {
    try {
      obj = JSON.parse(raw) as Record<string, unknown>;
    } catch {
      return null;
    }
  } else {
    obj = raw as Record<string, unknown>;
  }
  const lat = Number(obj.lat ?? obj.latitude);
  const lng = Number(obj.lng ?? obj.longitude);
  if (!Number.isFinite(lat) || !Number.isFinite(lng)) return null;
  return { lat, lng };
}

/** Device tracking: sessions, last position and the geofence list. */
export function DevicesPage() {
  const [selected, setSelected] = useState('');

  const sessions = useQuery({ queryKey: ['mobilocate', 'sessions'], queryFn: () => api.get<Session[]>('/api/mobilocate/sessions') });
  const geofences = useQuery({ queryKey: ['mobilocate', 'geofences'], queryFn: () => api.get<unknown[]>('/api/mobilocate/geofences') });

  const list = sessions.data ?? [];

  // Keep the selection valid as the session list changes.
  useEffect(() => {
    if (list.length === 0) {
      if (selected) setSelected('');
      return;
    }
    if (!list.some((s) => s.id === selected)) setSelected(list[0].id);
  }, [list, selected]);

  const current = list.find((s) => s.id === selected);
  const pos = current ? positionOf(current) : null;

  return (
    <AdminPage
      title="Device Tracking"
      subtitle="MobiLocate session last location and notification zone"
      actions={
        <button
          type="button"
          onClick={() => {
            void sessions.refetch();
            void geofences.refetch();
          }}
          className="rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground"
        >
          Refresh
        </button>
      }
    >
      <div className="grid grid-cols-1 gap-5 lg:grid-cols-[1fr_1fr]">
        <Panel title="active session" subtitle="Devices connected to the system via pairing code">
          {sessions.isLoading && <Skeleton rows={4} />}
          {sessions.isError && <ErrorState message="Failed to load session." onRetry={() => void sessions.refetch()} />}
          {sessions.data && list.length === 0 && (
            <EmptyState title="No session yet" hint="Connect the device from the MobiLocate app on your device and enter the pairing code." />
          )}
          {list.length > 0 && (
            <ul className="m-0 list-none p-0">
              {list.map((s) => {
                const p = positionOf(s);
                const active = s.id === selected;
                return (
                  <li key={s.id}>
                    <button
                      type="button"
                      onClick={() => setSelected(s.id)}
                      className={`flex w-full cursor-pointer items-center justify-between gap-3 border-b border-ground px-2.5 py-3 text-left last:border-0 ${active ? 'bg-tint' : 'hover:bg-ground'}`}
                    >
                      <div className="min-w-0">
                        <div className="truncate font-medium">
                          {s.device_name ?? s.device_model ?? s.device_id ?? `Session ${s.id.slice(0, 8)}`}
                        </div>
                        <div className="mt-0.5 flex items-center gap-2 text-[12.5px] text-ink-2">
                          <StatusPill status={s.status} />
                          <span className="font-mono">
                            {p ? `${p.lat.toFixed(5)}, ${p.lng.toFixed(5)}` : "There are no coordinates yet."}
                          </span>
                        </div>
                      </div>
                      <a
                        href={`/mobilocate/tracking/${encodeURIComponent(s.id)}`}
                        target="_blank"
                        rel="noopener noreferrer"
                        onClick={(e) => e.stopPropagation()}
                        className="shrink-0 rounded-control border border-line bg-card px-2.5 py-1.5 text-[13px] font-bold text-ink hover:bg-ground hover:no-underline"
                      >
                        Follow
                      </a>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
        </Panel>

        <div className="space-y-5">
          <Panel title="Latest position" subtitle={current ? "The coordinates last reported by the device." : "Choose a session first."}>
            {!current && <EmptyState title="A session has not been selected." />}
            {current && !pos && <EmptyState title="This session has no coordinates yet." hint="The device must allow location access." />}
            {current && pos && (
              <>
                <dl className="m-0 grid grid-cols-2 gap-3">
                  <div>
                    <dt className="text-xs text-ink-2">Latitude</dt>
                    <dd className="m-0 mt-0.5 font-mono text-[15px] font-bold">{pos.lat.toFixed(6)}</dd>
                  </div>
                  <div>
                    <dt className="text-xs text-ink-2">Longitude</dt>
                    <dd className="m-0 mt-0.5 font-mono text-[15px] font-bold">{pos.lng.toFixed(6)}</dd>
                  </div>
                </dl>
                <a
                  href={`https://www.openstreetmap.org/?mlat=${pos.lat}&mlon=${pos.lng}#map=16/${pos.lat}/${pos.lng}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="mt-4 inline-block rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground hover:no-underline"
                >
                  open in map
                </a>
                <a
                  href={`/mobilocate/tracking/${encodeURIComponent(current.id)}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="ml-2 mt-4 inline-block rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover hover:no-underline"
                >
                  Open the full tracking page
                </a>
              </>
            )}
          </Panel>

          <Panel title="Notification zones (Geofences)" subtitle="Notify when devices enter and leave an area">
            {geofences.isLoading && <Skeleton rows={2} />}
            {geofences.isError && <ErrorState message="Failed to load notification zone." onRetry={() => void geofences.refetch()} />}
            {geofences.data && geofences.data.length === 0 && (
              <EmptyState title="There is no notification zone yet." hint="Created from the full tracking page" />
            )}
            {geofences.data && geofences.data.length > 0 && (
              <p className="m-0 text-[13.5px]">have {geofences.data.length} Set area</p>
            )}
            <a
              href="/admin/mobilocate"
              className="mt-3 inline-block text-[13px] font-bold text-action"
            >
              Go to the full tracking page to create a notification zone →
            </a>
          </Panel>
        </div>
      </div>

      <Panel className="mt-5" title="Welding a new machine" subtitle="The pairing code is valid for 10 minutes and can only be used once.">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            window.alert("Create a pairing code from the full tracking page. (/admin/mobilocate)");
          }}
        >
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <Field label="Session" htmlFor="pairSession">
              <Select id="pairSession" value={selected} onChange={(e) => setSelected(e.target.value)}>
                {list.length === 0 && <option value="">No session yet</option>}
                {list.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.device_name ?? s.device_id ?? s.id.slice(0, 8)}
                  </option>
                ))}
              </Select>
            </Field>
            <Field label="Pairing code received from the device" htmlFor="pairCode" hint="Enter the code on the machine you want to connect.">
              <TextInput id="pairCode" placeholder="8 digits" autoComplete="off" />
            </Field>
          </div>
          <button type="submit" className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover">
            welding machine
          </button>
        </form>
      </Panel>
    </AdminPage>
  );
}
