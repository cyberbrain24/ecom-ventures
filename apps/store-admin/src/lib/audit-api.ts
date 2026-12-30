import { authorizedRequest } from './api';
import { readSession } from './session';

export interface StoreAuditLogEntry {
  id: string;
  action: 'DELETE' | 'UPDATE' | 'CREATE';
  module_name: string;
  record_id: string;
  record_label: string;
  actor_id: string;
  actor_email: string;
  actor_role: string;
  request_method: string;
  request_path: string;
  ip_address: string;
  user_agent: string;
  status_code: number;
  snapshot: Record<string, unknown>;
  created_at: string;
}

export interface StoreAuditKPIs {
  total_deletes: number;
  deletes_today: number;
  unique_users: number;
  unique_modules: number;
}

export interface StoreAuditListResponse {
  items: StoreAuditLogEntry[];
  kpis: StoreAuditKPIs;
  total: number;
  page: number;
  limit: number;
}

export async function fetchStoreAuditLogs(params: {
  action?: string;
  module_name?: string;
  search?: string;
  date_from?: string;
  date_to?: string;
  page?: number;
  limit?: number;
}): Promise<StoreAuditListResponse> {
  const q = new URLSearchParams();
  if (params.action) q.set('action', params.action);
  if (params.module_name) q.set('module_name', params.module_name);
  if (params.search) q.set('search', params.search);
  if (params.date_from) q.set('date_from', params.date_from);
  if (params.date_to) q.set('date_to', params.date_to);
  q.set('page', String(params.page ?? 1));
  q.set('limit', String(params.limit ?? 25));

  return authorizedRequest<StoreAuditListResponse>(`/audit-logs?${q.toString()}`, { method: 'GET' });
}

export async function fetchStoreAuditModules(): Promise<string[]> {
  return authorizedRequest<string[]>('/audit-logs/modules', { method: 'GET' });
}

export async function downloadStoreAuditExport(
  format: 'jsonl' | 'csv' | 'json',
  action: string,
  moduleName: string
): Promise<void> {
  const { session } = readSession();
  if (!session) throw new Error('Not signed in');
  const q = new URLSearchParams({ format });
  if (action && action !== 'ALL') q.set('action', action);
  if (moduleName) q.set('module_name', moduleName);

  const res = await fetch(`/api/v1/store/${encodeURIComponent(session.store.slug)}/audit-logs/export?${q.toString()}`, {
    method: 'GET',
    headers: { Authorization: `Bearer ${session.accessToken}` },
  });
  if (!res.ok) {
    throw new Error('Export failed (requires Store Owner or Super Admin).');
  }
  const blob = await res.blob();
  const ext = format === 'jsonl' ? 'log' : format;
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `audit-logs-${session.store.slug}.${ext}`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}
