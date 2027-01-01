/**
 * Form primitives and the modal dialog, in the admin design system.
 * One implementation of each control keeps every page consistent.
 */
import { useEffect, useId, useRef } from 'react';
import type { ReactNode } from 'react';

// ── Modal ──

export function Modal({
  open,
  title,
  subtitle,
  onClose,
  children,
  labelledBy,
  wide,
}: {
  open: boolean;
  title: string;
  subtitle?: string;
  onClose: () => void;
  children: ReactNode;
  labelledBy?: string;
  /** Wider card for content that needs room, e.g. a template preview. */
  wide?: boolean;
}) {
  const autoId = useId();
  const titleId = labelledBy ?? `modal-${autoId}`;
  const cardRef = useRef<HTMLDivElement>(null);

  // Escape closes; the backdrop click is handled by the wrapper.
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onClose]);

  // Focus the first control when opening.
  useEffect(() => {
    if (!open) return;
    const el = cardRef.current?.querySelector<HTMLElement>('input, select, textarea, button');
    el?.focus();
  }, [open]);

  if (!open) return null;

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-[rgba(16,24,32,0.45)] p-4"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div
        ref={cardRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className={`max-h-[90vh] w-full overflow-y-auto rounded-card bg-card p-6 shadow-lift ${
          wide ? 'max-w-[960px]' : 'max-w-[520px]'
        }`}
      >
        <h3 id={titleId} className="m-0 mb-1 text-lg font-bold tracking-[-0.01em]">
          {title}
        </h3>
        {subtitle && <p className="m-0 mb-4 text-[13px] text-ink-2">{subtitle}</p>}
        <div className={subtitle ? '' : 'mt-4'}>{children}</div>
      </div>
    </div>
  );
}

// ── Fields ──

const inputClass =
  'w-full rounded-control border border-line bg-card px-3 py-2.5 text-[15px] text-ink transition-colors ' +
  'placeholder:text-[#6b7280] hover:border-line-strong focus:border-action focus:outline-none focus:ring-[3px] focus:ring-tint';

export function Field({
  label,
  hint,
  error,
  required,
  children,
  htmlFor,
}: {
  label: string;
  hint?: string;
  error?: string;
  required?: boolean;
  children: ReactNode;
  htmlFor?: string;
}) {
  return (
    <div className="mb-4">
      <label htmlFor={htmlFor} className="mb-1.5 block text-[13.5px] font-medium">
        {label}
        {required && <span className="ml-1 text-red">*</span>}
      </label>
      {children}
      {hint && !error && <p className="mb-0 mt-1.5 text-[12.5px] text-ink-2">{hint}</p>}
      {error && <p className="mb-0 mt-1.5 text-[12.5px] text-red">{error}</p>}
    </div>
  );
}

export function TextInput(props: React.InputHTMLAttributes<HTMLInputElement>) {
  return <input {...props} className={inputClass} />;
}

export function TextArea(props: React.TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea {...props} className={inputClass + ' min-h-24 resize-y'} />;
}

export function Select({
  children,
  ...props
}: React.SelectHTMLAttributes<HTMLSelectElement> & { children: ReactNode }) {
  return (
    <select {...props} className={inputClass + ' cursor-pointer'}>
      {children}
    </select>
  );
}

export function FormError({ message }: { message?: string | null }) {
  if (!message) return null;
  return (
    <div role="alert" className="mb-4 rounded-control bg-red-tint px-3 py-2.5 text-[13.5px] text-red">
      {message}
    </div>
  );
}

export function FormSuccess({ message }: { message?: string | null }) {
  if (!message) return null;
  return (
    <div role="status" className="mb-4 rounded-control bg-tint px-3 py-2.5 text-[13.5px] text-action">
      {message}
    </div>
  );
}

export function ModalActions({ children }: { children: ReactNode }) {
  return <div className="mt-5 flex justify-end gap-2.5">{children}</div>;
}
