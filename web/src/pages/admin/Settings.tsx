import { useEffect, useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { EmptyState, ErrorState, Panel, Skeleton } from '../../components/ui';
import { Field, FormError, FormSuccess, Select, TextInput } from '../../components/forms';
import { api, type LineHealth } from '../../lib/api';

interface SettingsResponse {
  port?: string | number;
  env?: string;
  db_host?: string;
  db_name?: string;
  db_user?: string;
  line_channel_id?: string;
}

/**
 * System settings. Secrets are write-only: the server never returns the
 * channel secret or access token, so the fields start empty and an empty value
 * means "leave unchanged".
 */
export function SettingsPage() {
  const qc = useQueryClient();
  const [notice, setNotice] = useState<{ kind: 'ok' | 'err'; text: string } | null>(null);

  const [port, setPort] = useState('8080');
  const [env, setEnv] = useState('production');
  const [dbHost, setDbHost] = useState('');
  const [dbName, setDbName] = useState('');
  const [dbUser, setDbUser] = useState('');
  const [channelId, setChannelId] = useState('');
  const [channelSecret, setChannelSecret] = useState('');
  const [accessToken, setAccessToken] = useState('');
  const hydrated = useRef(false);

  const settings = useQuery({
    queryKey: ['admin', 'settings'],
    queryFn: () => api.get<SettingsResponse>('/api/admin/settings'),
    retry: false,
  });

  const health = useQuery({
    queryKey: ['line', 'health'],
    queryFn: () => api.get<LineHealth>('/api/line/health'),
    retry: false,
  });

  useEffect(() => {
    const s = settings.data;
    if (!s || hydrated.current) return;
    if (s.port !== undefined) setPort(String(s.port));
    if (s.env) setEnv(s.env);
    setDbHost(s.db_host ?? '');
    setDbName(s.db_name ?? '');
    setDbUser(s.db_user ?? '');
    setChannelId(s.line_channel_id ?? '');
    hydrated.current = true;
  }, [settings.data]);

  const save = useMutation({
    mutationFn: (payload: Record<string, unknown>) => api.put('/api/admin/settings', payload),
    onSuccess: () => {
      setNotice({ kind: 'ok', text: "Settings saved." });
      setChannelSecret('');
      setAccessToken('');
      void qc.invalidateQueries({ queryKey: ['line', 'health'] });
      window.setTimeout(() => setNotice(null), 4000);
    },
    onError: (err) => {
      setNotice({ kind: 'err', text: "Failed to save:" + err.message });
      window.setTimeout(() => setNotice(null), 5000);
    },
  });

  const lineConfigured = health.data?.line_configured;

  return (
    <AdminPage title="Settings" subtitle="Connecting to LINE server and database">
      {notice && (notice.kind === 'ok' ? <FormSuccess message={notice.text} /> : <FormError message={notice.text} />)}

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <Panel title="LINE connection" subtitle="Used for event notifications and Rich Menu.">
          <p className="m-0 mb-4">
            <span className={`inline-block rounded-full px-2.5 py-[3px] text-xs font-bold ${lineConfigured ? 'bg-tint text-action' : 'bg-amber-tint text-amber'}`}>
              {health.isLoading ? "Checking..." : lineConfigured ? "Connected" : "Not yet set"}
            </span>
          </p>

          <form
            onSubmit={(e) => {
              e.preventDefault();
              save.mutate({
                line_channel_id: channelId.trim(),
                ...(channelSecret ? { line_channel_secret: channelSecret } : {}),
                ...(accessToken ? { line_access_token: accessToken } : {}),
              });
            }}
          >
            <Field label="Channel ID" htmlFor="lineChannelId">
              <TextInput id="lineChannelId" value={channelId} onChange={(e) => setChannelId(e.target.value)} placeholder="2000000000" />
            </Field>
            <Field label="Channel Secret" hint="Blank = Keep the value (the server does not return the value)" htmlFor="lineChannelSecret">
              <TextInput id="lineChannelSecret" type="password" autoComplete="new-password" value={channelSecret} onChange={(e) => setChannelSecret(e.target.value)} />
            </Field>
            <Field label="Access Token" hint="Must be the Messaging API token in the same field as the Channel ID." htmlFor="lineAccessToken">
              <TextInput id="lineAccessToken" type="password" autoComplete="new-password" value={accessToken} onChange={(e) => setAccessToken(e.target.value)} />
            </Field>
            <button type="submit" disabled={save.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
              {save.isPending ? "Recording..." : "LINE record"}
            </button>
          </form>

          <p className="mb-0 mt-4 text-[12.5px] text-ink-2">
            LIFF: {health.data?.liff_configured ? "Already set" : "Not yet set (Member app required)"}
          </p>
        </Panel>

        <div>
          <Panel title="Server" subtitle="Basic application values" className="mb-5">
            <form
              onSubmit={(e) => {
                e.preventDefault();
                save.mutate({ port, env });
              }}
            >
              <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
                <Field label="Port" htmlFor="srvPort">
                  <TextInput id="srvPort" type="number" min={1} max={65535} value={port} onChange={(e) => setPort(e.target.value)} />
                </Field>
                <Field label="Environment" htmlFor="srvEnv">
                  <Select id="srvEnv" value={env} onChange={(e) => setEnv(e.target.value)}>
                    <option value="development">development</option>
                    <option value="production">production</option>
                  </Select>
                </Field>
              </div>
              <button type="submit" disabled={save.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
                Save
              </button>
            </form>
          </Panel>

          <Panel title="Database" subtitle="PostgreSQL that the app is currently connected to.">
            <form
              onSubmit={(e) => {
                e.preventDefault();
                save.mutate({ db_host: dbHost.trim(), db_name: dbName.trim(), db_user: dbUser.trim() });
              }}
            >
              <Field label="DB Host" htmlFor="dbHost">
                <TextInput id="dbHost" value={dbHost} onChange={(e) => setDbHost(e.target.value)} placeholder="localhost" />
              </Field>
              <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
                <Field label="DB Name" htmlFor="dbName">
                  <TextInput id="dbName" value={dbName} onChange={(e) => setDbName(e.target.value)} />
                </Field>
                <Field label="DB User" htmlFor="dbUser">
                  <TextInput id="dbUser" value={dbUser} onChange={(e) => setDbUser(e.target.value)} />
                </Field>
              </div>
              <button type="submit" disabled={save.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
                Save
              </button>
            </form>
          </Panel>
        </div>
      </div>

      {settings.isLoading && <Panel className="mt-5"><Skeleton rows={3} /></Panel>}
      {settings.isError && (
        <Panel className="mt-5">
          <ErrorState message="Failed to load settings. (May require admin rights)" onRetry={() => void settings.refetch()} />
        </Panel>
      )}
      {settings.data && Object.keys(settings.data).length === 0 && (
        <Panel className="mt-5"><EmptyState title="There are no settings saved yet." hint="Default values come from environment variables." /></Panel>
      )}
    </AdminPage>
  );
}
