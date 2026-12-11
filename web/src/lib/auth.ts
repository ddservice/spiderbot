import { useCallback } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api, HttpError, type User } from './api';

/**
 * Session state for the admin panel.
 *
 * The JWT lives in an HttpOnly cookie, so the only way to know whether a
 * session exists is to ask the server (/api/auth/me). A 401 is the normal
 * "logged out" answer, not an error worth surfacing.
 */

const ME_KEY = ['auth', 'me'] as const;

export function useSession() {
  const query = useQuery({
    queryKey: ME_KEY,
    queryFn: async (): Promise<User | null> => {
      try {
        return await api.get<User>('/api/auth/me');
      } catch (err) {
        if (err instanceof HttpError && (err.status === 401 || err.status === 403)) return null;
        throw err;
      }
    },
    retry: false,
    staleTime: 30_000,
  });

  return {
    user: query.data ?? null,
    isLoading: query.isLoading,
    isAuthed: Boolean(query.data),
    refetch: query.refetch,
  };
}

export function usePasswordLogin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { username: string; password: string }) =>
      api.post<{ token: string; data: User }>('/api/auth/login', input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ME_KEY });
    },
  });
}

export function useLogout() {
  const qc = useQueryClient();
  return useCallback(async () => {
    try {
      await api.post('/api/auth/logout');
    } catch {
      /* already signed out */
    }
    await qc.invalidateQueries({ queryKey: ME_KEY });
  }, [qc]);
}
