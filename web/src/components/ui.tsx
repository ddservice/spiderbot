/**
 * Shared UI primitives in the admin design system: status pill, page states
 * (loading / empty / error with retry), and the read-receipt mark.
 */
import type { ReactNode } from 'react';
import { Icon } from './Icons';

// ── Status pill ──

const STATUS_MAP: Record<string, { cls: string; label: string }> = {
  active: { cls: 'bg-tint text-action', label: 'ใช้งาน' },
  pending: { cls: 'bg-amber-tint text-amber', label: 'รอตรวจ' },
  expired: { cls: 'bg-gray-tint text-ink-2', label: 'หมดอายุ' },
  deleted: { cls: 'bg-gray-tint text-ink-2 line-through', label: 'ลบแล้ว' },
  paused: { cls: 'bg-gray-tint text-ink-2', label: 'หยุดชั่วคราว' },
  suspended: { cls: 'bg-red-tint text-red', label: 'ระงับ' },
  connected: { cls: 'bg-tint text-action', label: 'เชื่อมต่อแล้ว' },
  tracking: { cls: 'bg-tint text-action', label: 'ติดตามอยู่' },
  disconnected: { cls: 'bg-gray-tint text-ink-2', label: 'ตัดการเชื่อมต่อ' },
  completed: { cls: 'bg-tint text-action', label: 'เสร็จสิ้น' },
  stopped: { cls: 'bg-gray-tint text-ink-2', label: 'หยุดแล้ว' },
  running: { cls: 'bg-tint text-action', label: 'กำลังทดสอบ' },
};

export function StatusPill({ status }: { status?: string }) {
  const v = STATUS_MAP[status ?? ''] ?? {
    cls: 'bg-gray-tint text-ink-2',
    label: status || 'ไม่ทราบ',
  };
  return (
    <span className={`inline-block whitespace-nowrap rounded-full px-2.5 py-[3px] text-xs font-bold ${v.cls}`}>
      {v.label}
    </span>
  );
}

// ── Page states ──

export function Skeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div className="space-y-3" aria-hidden="true">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="skeleton h-3" style={{ width: `${60 - i * 8}%` }} />
      ))}
    </div>
  );
}

export function EmptyState({
  title,
  hint,
  action,
}: {
  title: string;
  hint?: string;
  action?: ReactNode;
}) {
  return (
    <div className="px-2.5 py-5 text-center text-[13px] leading-relaxed text-ink-2">
      <div>{title}</div>
      {hint && <div className="mt-1 text-xs">{hint}</div>}
      {action && <div className="mt-3">{action}</div>}
    </div>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="px-2.5 py-5 text-center text-[13px] text-red">
      <div>{message}</div>
      {onRetry && (
        <button
          type="button"
          onClick={onRetry}
          className="mt-2 cursor-pointer border-none bg-transparent p-0 font-bold text-action"
        >
          ลองใหม่
        </button>
      )}
    </div>
  );
}

// ── Read receipt (the signature move) ──

export interface ReceiptProps {
  /** opened + granted location */
  withLocation?: boolean;
  animate?: boolean;
}

export function ReadReceipt({ withLocation, animate }: ReceiptProps) {
  const common = {
    size: 22,
    className: animate ? 'receipt-draw' : undefined,
    stroke: withLocation ? 'var(--color-action)' : 'var(--color-ink-2)',
    strokeWidth: 2.4,
  };
  return (
    <span
      className="shrink-0"
      title={withLocation ? 'เหยื่อเปิดแล้ว + ให้พิกัด' : 'เหยื่อเปิดแล้ว'}
    >
      {withLocation ? <Icon.CheckDouble {...common} /> : <Icon.Check {...common} />}
    </span>
  );
}

// ── Small helpers ──

export function Alert({
  tone = 'warn',
  children,
}: {
  tone?: 'warn' | 'error' | 'info';
  children: ReactNode;
}) {
  const cls =
    tone === 'error'
      ? 'bg-red-tint text-red'
      : tone === 'info'
        ? 'bg-tint text-action'
        : 'bg-amber-tint text-amber';
  return (
    <div role="status" className={`mb-5 flex items-center gap-2.5 rounded-control px-3.5 py-2.5 text-[13.5px] leading-snug ${cls}`}>
      <Icon.Warn size={18} className="shrink-0" />
      <div>{children}</div>
    </div>
  );
}

export function Panel({
  title,
  subtitle,
  action,
  children,
  className = '',
}: {
  title?: string;
  subtitle?: string;
  action?: ReactNode;
  children: ReactNode;
  className?: string;
}) {
  return (
    <section className={`rounded-card bg-card p-5 shadow-card ${className}`}>
      {(title || action) && (
        <div className="mb-3.5 flex items-start justify-between gap-3">
          <div>
            {title && <h2 className="m-0 text-base font-bold tracking-[-0.01em]">{title}</h2>}
            {subtitle && <p className="m-0 mt-1 text-[12.5px] text-ink-2">{subtitle}</p>}
          </div>
          {action}
        </div>
      )}
      {children}
    </section>
  );
}

export function formatNumber(n: number | null | undefined): string {
  if (n === null || n === undefined || Number.isNaN(n)) return '—';
  return Number(n).toLocaleString('th-TH');
}

export function formatTime(value: string | Date | null | undefined): string {
  if (!value) return '—';
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return String(value);
  return d.toLocaleTimeString('th-TH', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

export function formatDate(value: string | Date | null | undefined): string {
  if (!value) return '—';
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return String(value);
  return d.toLocaleDateString('th-TH', { day: '2-digit', month: 'short', year: 'numeric' });
}
