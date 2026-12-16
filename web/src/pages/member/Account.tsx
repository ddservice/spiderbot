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
        ? 'เข้าสู่ระบบด้วยบัญชี'
        : 'ยังไม่ได้เข้าสู่ระบบ';

  return (
    <Shell groups={MEMBER_NAV} tabs={MEMBER_TABS} brandSub="Member App" accountName={liff.accountName} onLogout={() => void logout()}>
      <div className="mb-5">
        <h1 className="m-0 mb-1 text-[24px] font-bold tracking-[-0.02em]">Account</h1>
        <p className="m-0 text-[13.5px] text-ink-2">ข้อมูลบัญชีและสถานะการเชื่อมต่อ LINE</p>
      </div>

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <Panel title="ข้อมูลบัญชี">
          <dl className="m-0 grid gap-3">
            <Row label="ชื่อ" value={liff.accountName ?? session.user?.name ?? '—'} />
            <Row label="ชื่อผู้ใช้" value={session.user?.username ?? '—'} />
            <Row label="สิทธิ์" value={session.user?.role ?? '—'} />
            <Row label="สถานะ" value={session.user?.status ?? (liff.status === 'pending' ? 'pending' : '—')} />
            <Row label="แหล่งที่มาของเซสชัน" value={source} />
          </dl>
        </Panel>

        <Panel title="การเชื่อมต่อ LINE" subtitle="สถานะ LIFF ของแอปนี้">
          <dl className="m-0 grid gap-3">
            <Row label="เปิดจาก LINE" value={liff.inClient ? 'ใช่' : 'ไม่ใช่ (เบราว์เซอร์ปกติ)'} />
            <Row label="LINE บนเซิร์ฟเวอร์" value={liff.configured ? 'ตั้งค่าแล้ว' : 'ยังไม่ได้ตั้งค่า'} />
            <Row label="LIFF ID" value={liff.configured ? 'พร้อมใช้งาน' : '—'} />
          </dl>

          {!liff.inClient && (
            <p className="mb-0 mt-4 text-[12.5px] text-ink-2">
              แอปสมาชิกควรเปิดจาก LINE (Rich Menu) เพื่อใช้บัญชี LINE โดยอัตโนมัติ
            </p>
          )}

          <button
            type="button"
            onClick={() => void logout()}
            className="mt-5 inline-flex cursor-pointer items-center gap-2 rounded-control border border-red-tint bg-card px-4 py-2.5 text-sm font-bold text-red hover:bg-red-tint"
          >
            ออกจากระบบ
          </button>
        </Panel>
      </div>

      <p className="mt-6 text-center text-[12.5px] text-ink-3">
        ต้องใช้แผงควบคุมเต็มรูปแบบ?{' '}
        <Link to="/admin/dashboard" className="font-bold text-action">
          ไปที่แผงผู้ดูแล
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
