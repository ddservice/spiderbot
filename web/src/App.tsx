import { Navigate, Route, Routes } from 'react-router-dom';
import { Suspense, lazy } from 'react';
import type { ReactNode } from 'react';
import { useSession } from './lib/auth';
import { useLiff } from './lib/liff';
import { Brand } from './components/Shell';
import { Skeleton } from './components/ui';

// Route-level code splitting: a LIFF app opens on mobile data, so each page is
// fetched only when visited instead of shipping the whole panel up front.
const LoginPage = lazy(() => import('./pages/admin/Login').then((m) => ({ default: m.LoginPage })));
const DashboardPage = lazy(() => import('./pages/admin/Dashboard').then((m) => ({ default: m.DashboardPage })));
const CampaignsPage = lazy(() => import('./pages/admin/Campaigns').then((m) => ({ default: m.CampaignsPage })));
const TemplatesPage = lazy(() => import('./pages/admin/Templates').then((m) => ({ default: m.TemplatesPage })));
const TemplateImportPage = lazy(() => import('./pages/admin/TemplateImport').then((m) => ({ default: m.TemplateImportPage })));
const TemplateNewPage = lazy(() => import('./pages/admin/TemplateEditor').then((m) => ({ default: m.TemplateNewPage })));
const TemplateEditPage = lazy(() => import('./pages/admin/TemplateEditor').then((m) => ({ default: m.TemplateEditPage })));
const MediaPage = lazy(() => import('./pages/admin/Media').then((m) => ({ default: m.MediaPage })));
const DevicesPage = lazy(() => import('./pages/admin/Devices').then((m) => ({ default: m.DevicesPage })));
const HitsPage = lazy(() => import('./pages/admin/Hits').then((m) => ({ default: m.HitsPage })));
const AnalyticsPage = lazy(() => import('./pages/admin/Analytics').then((m) => ({ default: m.AnalyticsPage })));
const ABTestPage = lazy(() => import('./pages/admin/ABTest').then((m) => ({ default: m.ABTestPage })));
const ZeroClickPage = lazy(() => import('./pages/admin/ZeroClick').then((m) => ({ default: m.ZeroClickPage })));
const UsersPage = lazy(() => import('./pages/admin/Users').then((m) => ({ default: m.UsersPage })));
const WebhooksPage = lazy(() => import('./pages/admin/Webhooks').then((m) => ({ default: m.WebhooksPage })));
const AuditPage = lazy(() => import('./pages/admin/Webhooks').then((m) => ({ default: m.AuditPage })));
const SettingsPage = lazy(() => import('./pages/admin/Settings').then((m) => ({ default: m.SettingsPage })));
const MemberHomePage = lazy(() => import('./pages/member/Home').then((m) => ({ default: m.MemberHomePage })));
const MemberCampaignsPage = lazy(() => import('./pages/member/Home').then((m) => ({ default: m.MemberCampaignsPage })));
const MemberNewPage = lazy(() => import('./pages/member/Build').then((m) => ({ default: m.MemberBuildPage })));
const MemberAccountPage = lazy(() => import('./pages/member/Account').then((m) => ({ default: m.MemberAccountPage })));

/**
 * Route trees:
 *   /admin/*   the control room (password session, or a LIFF session inside LINE)
 *   /member/*  the operator app opened from the LINE rich menu (LIFF session)
 *
 * Both share one session cookie, so a LIFF sign-in also unlocks /admin.
 */
export function App() {
  return (
    <Suspense fallback={<RouteFallback />}>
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

      <Route path="/admin/dashboard" element={<RequireAdmin><DashboardPage /></RequireAdmin>} />
      <Route path="/admin/campaigns" element={<RequireAdmin><CampaignsPage /></RequireAdmin>} />
      <Route path="/admin/templates" element={<RequireAdmin><TemplatesPage /></RequireAdmin>} />
      <Route path="/admin/templates/new" element={<RequireAdmin><TemplateNewPage /></RequireAdmin>} />
      <Route path="/admin/templates/:slug/edit" element={<RequireAdmin><TemplateEditPage /></RequireAdmin>} />
      <Route path="/admin/templates/import" element={<RequireAdmin><TemplateImportPage /></RequireAdmin>} />
      <Route path="/admin/media" element={<RequireAdmin><MediaPage /></RequireAdmin>} />
      <Route path="/admin/devices" element={<RequireAdmin><DevicesPage /></RequireAdmin>} />
      <Route path="/admin/hits" element={<RequireAdmin><HitsPage /></RequireAdmin>} />
      <Route path="/admin/analytics" element={<RequireAdmin><AnalyticsPage /></RequireAdmin>} />
      <Route path="/admin/ab-test" element={<RequireAdmin><ABTestPage /></RequireAdmin>} />
      <Route path="/admin/zero-click" element={<RequireAdmin><ZeroClickPage /></RequireAdmin>} />
      <Route path="/admin/users" element={<RequireAdmin><UsersPage /></RequireAdmin>} />
      <Route path="/admin/webhooks" element={<RequireAdmin><WebhooksPage /></RequireAdmin>} />
      <Route path="/admin/audit" element={<RequireAdmin><AuditPage /></RequireAdmin>} />
      <Route path="/admin/settings" element={<RequireAdmin><SettingsPage /></RequireAdmin>} />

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
    </Suspense>
  );
}

/** Shown while a route chunk is being fetched. */
function RouteFallback() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-ground">
      <div className="w-full max-w-xs text-center">
        <div className="mb-4 flex justify-center"><Brand size={40} /></div>
        <Skeleton rows={2} />
        <p className="mt-4 text-[13px] text-ink-2">Loading…</p>
      </div>
    </div>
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
          <p className="mt-4 text-[13px] text-ink-2">Preparing the system...</p>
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
        <h1 className="m-0 mb-2 text-xl font-bold tracking-[-0.01em]">Open from LINE to use.</h1>
        <p className="m-0 text-[13.5px] leading-relaxed text-ink-2">
          {liff.status === 'pending'
            ? liff.pendingMessage
            : "The member app uses your LINE account. Please open it through the Rich Menu in LINE OA."}
        </p>
        {liff.status === 'error' && liff.errorMessage && (
          <p className="mt-3 text-[12.5px] text-red">{liff.errorMessage}</p>
        )}
        <a href="/admin/login" className="mt-5 inline-block text-[13px] font-bold text-action">
          Log in with the administrator account.
        </a>
      </main>
    </div>
  );
}
