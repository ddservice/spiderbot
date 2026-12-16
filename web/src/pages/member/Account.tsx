import { Link } from 'react-router-dom';
import { Shell } from '../../components/Shell';
import { MEMBER_NAV, MEMBER_TABS } from '../../components/nav';
import { Panel } from '../../components/ui';
import { useLiff } from '../../lib/liff';
import { useLogout, useSession } from '../../lib/auth';

/** Member account page: identity, session source, and sign-out. */
export function MemberAccountPage() {
  const liff = useLiff();
  const logout = useLogout();
  const session = useSession();

  const source =
    liff.status === 'ready'
      ? 'LINE (LIFF)'
      : session.isAuthed
        ? "Log in with account"
        : "Not logged in yet";

  return (
    <Shell groups={MEMBER_NAV} tabs={MEMBER_TABS} brandSub="Member App" accountName={liff.accountName} onLogout={() => void logout()}>
      <div className="mb-5">
        <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">Account</h1>
        <p className="m-0 text-[13.5px] text-ink-2">Account information and LINE connection status</p>
      </div>

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <Panel title="Account information">
          <dl className="m-0 grid gap-3">
            <Row label="Name" value={liff.accountName ?? session.user?.name ?? '—'} />
            <Row label="Username" value={session.user?.username ?? '—'} />
            <Row label="Rights" value={session.user?.role ?? '—'} />
            <Row label="Status" value={session.user?.status ?? (liff.status === 'pending' ? 'pending' : '—')} />
            <Row label="Session source" value={source} />
          </dl>
        </Panel>

        <Panel title="LINE connection" subtitle="LIFF status of this app">
          <dl className="m-0 grid gap-3">
            <Row label="Open from LINE" value={liff.inClient ? "Yes" : "No (normal browser)"} />
            <Row label="LINE on the server" value={liff.configured ? "Already set" : "Not yet set"} />
        <Row label="LIFF ID" value={liff.configured ? 'Available' : '—'} />
          </dl>

          {!liff.inClient && (
            <p className="mb-0 mt-4 text-[12.5px] text-ink-2">
              Member apps should be opened from LINE (Rich Menu) to automatically use your LINE account.
            </p>
          )}

          <button
            type="button"
            onClick={() => void logout()}
            className="mt-5 inline-flex cursor-pointer items-center gap-2 rounded-control border border-red-tint bg-card px-4 py-2.5 text-sm font-bold text-red hover:bg-red-tint"
          >
            Log out
          </button>
        </Panel>
      </div>

      <p className="mt-6 text-center text-[12.5px] text-ink-3">
        Need a full control panel?{' '}
        <Link to="/admin/dashboard" className="font-bold text-action">
          Go to admin panel
        </Link>
      </p>
    </Shell>
  );
}

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-baseline justify-between gap-3 border-b border-ground pb-2.5 last:border-0">
      <dt className="text-[13px] text-ink-2">{label}</dt>
      <dd className="m-0 text-right text-[13.5px] font-medium">{value}</dd>
    </div>
  );
}
