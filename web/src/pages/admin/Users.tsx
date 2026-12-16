import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AdminPage } from '../../components/Page';
import { Icon } from '../../components/Icons';
import { EmptyState, ErrorState, Panel, Skeleton, StatusPill } from '../../components/ui';
import { Field, FormError, Modal, ModalActions, Select, TextInput } from '../../components/forms';
import { api, type User } from '../../lib/api';

const ROLES = ['admin', 'manager', 'operator', 'viewer'] as const;
const STATUSES = ['active', 'pending', 'suspended', 'inactive', 'expired'] as const;

interface UserForm {
  id?: string;
  name: string;
  username: string;
  password: string;
  email: string;
  phone: string;
  role: string;
  status: string;
}

const EMPTY: UserForm = {
  name: '',
  username: '',
  password: '',
  email: '',
  phone: '',
  role: 'operator',
  status: 'active',
};

/** Account management: create, edit, delete, with role and status control. */
export function UsersPage() {
  const qc = useQueryClient();
  const [editing, setEditing] = useState<UserForm | null>(null);

  const users = useQuery({ queryKey: ['admin', 'users'], queryFn: () => api.get<User[]>('/api/admin/users') });

  const save = useMutation({
    mutationFn: (form: UserForm) => {
      const body = {
        name: form.name.trim(),
        username: form.username.trim(),
        email: form.email.trim(),
        phone: form.phone.trim(),
        role: form.role,
        status: form.status,
        ...(form.password ? { password: form.password } : {}),
      };
      return form.id
        ? api.put(`/api/admin/users/${encodeURIComponent(form.id)}`, body)
        : api.post('/api/admin/users', { ...body, password: form.password });
    },
    onSuccess: () => {
      setEditing(null);
      void qc.invalidateQueries({ queryKey: ['admin', 'users'] });
    },
  });

  const remove = useMutation({
    mutationFn: (id: string) => api.del(`/api/admin/users/${encodeURIComponent(id)}`),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin', 'users'] }),
  });

  const list = users.data ?? [];

  return (
    <AdminPage
      title="Users"
      subtitle={`Manage accounts and permissions (${list.length} accounts)`}
      actions={
        <button
          type="button"
          onClick={() => setEditing({ ...EMPTY })}
          className="inline-flex cursor-pointer items-center gap-2 rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover"
        >
          <Icon.Plus size={18} />
          add user
        </button>
      }
    >
      <Panel>
        {users.isLoading && <Skeleton rows={4} />}
        {users.isError && <ErrorState message="Failed to load user." onRetry={() => void users.refetch()} />}
        {users.data && list.length === 0 && <EmptyState title="There are no users yet." />}
        {list.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[13.5px]">
              <thead>
                <tr>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Name</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Contact</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Rights</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-left text-[12.5px] font-medium text-ink-2">Status</th>
                  <th scope="col" className="border-b border-line px-2.5 py-2 text-right text-[12.5px] font-medium text-ink-2">action</th>
                </tr>
              </thead>
              <tbody>
                {list.map((u) => (
                  <tr key={u.id} className="transition-colors hover:bg-ground">
                    <td className="border-b border-ground px-2.5 py-2.5">
                      <div className="font-medium">{u.name || u.username}</div>
                      <div className="text-[11.5px] text-ink-3">@{u.username}</div>
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5 text-[12.5px] text-ink-2">
                      {u.email || '—'}
                      {u.phone ? <div className="text-[11.5px]">{u.phone}</div> : null}
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5">
                      <span className="rounded bg-purple-tint px-2 py-1 text-xs font-bold text-purple">{u.role}</span>
                    </td>
                    <td className="border-b border-ground px-2.5 py-2.5"><StatusPill status={u.status} /></td>
                    <td className="whitespace-nowrap border-b border-ground px-2.5 py-2.5 text-right">
                      <button
                        type="button"
                        onClick={() =>
                          setEditing({
                            id: u.id,
                            name: u.name ?? '',
                            username: u.username ?? '',
                            password: '',
                            email: u.email ?? '',
                            phone: u.phone ?? '',
                            role: u.role ?? 'operator',
                            status: u.status ?? 'active',
                          })
                        }
                        className="cursor-pointer rounded-control border border-line bg-card px-2.5 py-1.5 text-[13px] font-bold text-ink hover:bg-ground"
                      >
                        Edit
                      </button>{' '}
                      <button
                        type="button"
                        onClick={() => {
                          if (window.confirm(`Delete account"${u.username}"?`)) remove.mutate(u.id);
                        }}
                        disabled={remove.isPending}
                        className="cursor-pointer rounded-control border border-red-tint bg-card px-2.5 py-1.5 text-[13px] font-bold text-red hover:bg-red-tint disabled:opacity-60"
                      >
                        Delete
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>

      <Modal
        open={editing !== null}
        onClose={() => setEditing(null)}
        title={editing?.id ? "Edit user" : "add user"}
        subtitle={editing?.id ? "Leave your password blank if you don't want to change it." : "Set your username, password, and permissions."}
      >
        {editing && (
          <form
            onSubmit={(e) => {
              e.preventDefault();
              save.mutate(editing);
            }}
          >
            <FormError message={save.error?.message} />
            <Field label="Name-Surname" required htmlFor="uName">
              <TextInput id="uName" value={editing.name} onChange={(e) => setEditing({ ...editing, name: e.target.value })} />
            </Field>
            <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
              <Field label="Username" required htmlFor="uUsername">
                <TextInput id="uUsername" value={editing.username} autoComplete="off" onChange={(e) => setEditing({ ...editing, username: e.target.value })} />
              </Field>
              <Field
                label={editing.id ? "New Password" : 'Password'}
                required={!editing.id}
                hint={editing.id ? "Leave blank = keep the original code" : "At least 6 characters"}
                htmlFor="uPassword"
              >
                <TextInput id="uPassword" type="password" autoComplete="new-password" value={editing.password} onChange={(e) => setEditing({ ...editing, password: e.target.value })} />
              </Field>
              <Field label="Email" htmlFor="uEmail">
                <TextInput id="uEmail" type="email" value={editing.email} onChange={(e) => setEditing({ ...editing, email: e.target.value })} />
              </Field>
              <Field label="Phone" htmlFor="uPhone">
                <TextInput id="uPhone" type="tel" value={editing.phone} onChange={(e) => setEditing({ ...editing, phone: e.target.value })} />
              </Field>
              <Field label="Rights (Role)" htmlFor="uRole">
                <Select id="uRole" value={editing.role} onChange={(e) => setEditing({ ...editing, role: e.target.value })}>
                  {ROLES.map((r) => <option key={r} value={r}>{r}</option>)}
                </Select>
              </Field>
              <Field label="Status" htmlFor="uStatus">
                <Select id="uStatus" value={editing.status} onChange={(e) => setEditing({ ...editing, status: e.target.value })}>
                  {STATUSES.map((s) => <option key={s} value={s}>{s}</option>)}
                </Select>
              </Field>
            </div>
            <ModalActions>
              <button type="button" onClick={() => setEditing(null)} className="cursor-pointer rounded-control border border-line bg-card px-4 py-2.5 text-sm font-bold text-ink hover:bg-ground">Cancel</button>
              <button type="submit" disabled={save.isPending} className="cursor-pointer rounded-control border-none bg-action px-4 py-2.5 text-sm font-bold text-white hover:bg-action-hover disabled:opacity-60">
                {save.isPending ? "Recording..." : "Save"}
              </button>
            </ModalActions>
          </form>
        )}
      </Modal>
    </AdminPage>
  );
}
