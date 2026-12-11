import { Navigate, Route, Routes } from 'react-router-dom';
import type { ReactNode } from 'react';
import { useSession } from './lib/auth';
import { useLiff } from './lib/liff';
import { Brand } from './components/Shell';
import { Skeleton } from './components/ui';
import { LoginPage } from './pages/admin/Login';
import { DashboardPage } from './pages/admin/Dashboard';
import { MemberHomePage, MemberCampaignsPage } from './pages/member/Home';
import { MemberNewPage } from './pages/member/NewCampaign';
import { MemberAccountPage } from './pages/member/Account';
import { LegacyNotice } from './pages/LegacyNotice';

/**
 * Route trees:
 *   /admin/*   the control room (password session, or a LIFF session inside LINE)
 *   /member/*  the operator app opened from the LINE rich menu (LIFF session)
 *
 * Both share one session cookie, so a LIFF sign-in also unlocks /admin.
 */
export function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/admin/dashboard" replace />} />

      <Route
        path="/admin/login"
        element={
          <PublicOnly>
            <LoginPage />
          </PublicOnly>
        }
      />
      <Route
        path="/admin/dashboard"
        element={
          <RequireAdmin>
            <DashboardPage />
          </RequireAdmin>
        }
      />

      {/* Admin pages not yet rebuilt: send them to the deployed HTML panel. */}
      <Route path="/admin/*" element={<RequireAdmin><LegacyNotice /></RequireAdmin>} />

      <Route
        path="/member"
        element={
          <RequireMember>
            <MemberHomePage />
          </RequireMember>
        }
      />
      <Route
        path="/member/campaigns"
        element={
          <RequireMember>
            <MemberCampaignsPage />
          </RequireMember>
        }
      />
      <Route
        path="/member/new"
        element={
          <RequireMember>
            <MemberNewPage />
          </RequireMember>
        }
      />
      <Route
        path="/member/account"
        element={
          <RequireMember>
            <MemberAccountPage />
          </RequireMember>
        }
      />

      <Route path="*" element={<Navigate to="/admin/dashboard" replace />} />
    </Routes>
  );
}

/** Waits for both the LIFF boot and the server session before deciding. */
function Gate({ children }: { children: ReactNode }) {
  const liff = useLiff();
  const session = useSession();

  const booting = liff.status === 'loading' || liff.status === 'idle';
  if (booting || session.isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-ground">
        <div className="w-full max-w-xs text-center">
          <div className="mb-4 flex justify-center"><Brand size={40} /></div>
          <Skeleton rows={2} />
          <p className="mt-4 text-[13px] text-ink-2">กำลังเตรียมระบบ…</p>
        </div>
      </div>
    );
  }

  return <>{children}</>;
}

function RequireAdmin({ children }: { children: ReactNode }) {
  const liff = useLiff();
  const session = useSession();

  // Inside LINE, a LIFF-authenticated session counts as signed in.
  const authed = session.isAuthed || liff.status === 'ready';
  if (!authed) return <Navigate to="/admin/login" replace />;

  return <Gate>{children}</Gate>;
}

function RequireMember({ children }: { children: ReactNode }) {
  const liff = useLiff();
  const session = useSession();

  const authed = liff.status === 'ready' || session.isAuthed;
  if (!authed) return <MemberEntryNotice />;

  return <Gate>{children}</Gate>;
}

function PublicOnly({ children }: { children: ReactNode }) {
  const liff = useLiff();
  const session = useSession();

  if (session.isAuthed || liff.status === 'ready') {
    return <Navigate to="/admin/dashboard" replace />;
  }
  return <>{children}</>;
}

/** Member app opened somewhere the session cannot exist yet. */
function MemberEntryNotice() {
  const liff = useLiff();
  return (
    <div className="flex min-h-screen items-center justify-center bg-ground px-4">
      <main className="w-full max-w-[400px] rounded-card bg-card p-8 text-center shadow-card">
        <div className="mb-4 flex justify-center"><Brand size={40} /></div>
        <h1 className="m-0 mb-2 text-xl font-bold tracking-[-0.01em]">เปิดจาก LINE เพื่อใช้งาน</h1>
        <p className="m-0 text-[13.5px] leading-relaxed text-ink-2">
          {liff.status === 'pending'
            ? liff.pendingMessage
            : 'แอปสมาชิกใช้บัญชี LINE ของคุณ กรุณาเปิดผ่าน Rich Menu ใน LINE OA'}
        </p>
        {liff.status === 'error' && liff.errorMessage && (
          <p className="mt-3 text-[12.5px] text-red">{liff.errorMessage}</p>
        )}
        <a href="/admin/login" className="mt-5 inline-block text-[13px] font-bold text-action">
          เข้าสู่ระบบด้วยบัญชีผู้ดูแล
        </a>
      </main>
    </div>
  );
}
