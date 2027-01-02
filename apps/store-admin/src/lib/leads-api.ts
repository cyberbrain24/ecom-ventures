import { authorizedRequest } from './api';
import { readSession } from './session';

export type LeadStatus =
  | 'NEW'
  | 'CONTACTED'
  | 'INTERESTED'
  | 'SITE_VISIT'
  | 'QUOTATION_SENT'
  | 'NEGOTIATION'
  | 'WON'
  | 'LOST';

export type LeadSource =
  | 'WEBSITE_FORM'
  | 'MESSENGER'
  | 'INSTAGRAM'
  | 'WHATSAPP'
  | 'EMAIL'
  | 'LINKEDIN_MANUAL'
  | 'META_LEAD_ADS'
  | 'CSV_IMPORT'
  | 'MANUAL'
  | 'ABANDONED_CHECKOUT';

export type LeadChannel =
  | 'WEBSITE_FORM'
  | 'EMAIL'
  | 'MESSENGER'
  | 'INSTAGRAM'
  | 'WHATSAPP'
  | 'LINKEDIN_MANUAL'
  | 'INTERNAL_NOTE';

export interface LeadRecord {
  id: string;
  lead_code: string;
  mode: 'RETAIL' | 'B2B';
  company_name: string;
  contact_name: string;
  phone: string;
  phone_normalized: string;
  email: string;
  address: string;
  area: string;
  industry: string;
  service_needed: string;
  job_size: string;
  timeline: string;
  estimated_value: number;
  source: LeadSource;
  status: LeadStatus;
  assigned_to_id: string;
  assigned_to_email: string;
  notes: string;
  next_followup_at: string | null;
  followup_step: number;
  followup_paused: boolean;
  ai_enabled: boolean;
  ai_handoff_reason: string;
  unread_count: number;
  last_message_at: string | null;
  last_message_preview: string;
  converted_order_id: string | null;
  converted_project_id: string | null;
  created_at: string;
  updated_at: string;
}

export interface LeadMessage {
  id: string;
  lead_id: string;
  channel: LeadChannel;
  direction: 'INBOUND' | 'OUTBOUND' | 'INTERNAL';
  sender_type: 'CUSTOMER' | 'AI' | 'STAFF' | 'SYSTEM';
  sender_name: string;
  body: string;
  attachments: unknown[];
  external_message_id: string;
  is_read: boolean;
  created_at: string;
}

export interface SavedReply {
  id: string;
  title: string;
  shortcut: string;
  body: string;
  language: string;
  category: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface LeadAutomationSettings {
  store_mode: 'RETAIL' | 'B2B';
  ai_enabled: boolean;
  ai_brand_voice: string;
  ai_services_summary: string;
  ai_handoff_keywords: string[];
  followup_days: number[];
  auto_assign_default_email: string;
  daily_email_limit: number;
  updated_at?: string;
}

export interface LeadKPIs {
  total_leads: number;
  new_leads: number;
  unread_chats: number;
  site_visits: number;
  quotations_sent: number;
  won_count: number;
  won_value: number;
  overdue_followups: number;
  human_takeovers: number;
}

export interface LeadDetailResponse {
  lead: LeadRecord;
  messages: LeadMessage[];
}

export async function fetchLeadKPIs(): Promise<LeadKPIs> {
  return authorizedRequest<LeadKPIs>('/leads/kpis');
}

export async function fetchLeads(params: {
  status?: string;
  source?: string;
  search?: string;
  overdue?: boolean;
}): Promise<LeadRecord[]> {
  const q = new URLSearchParams();
  if (params.status && params.status !== 'ALL') q.set('status', params.status);
  if (params.source && params.source !== 'ALL') q.set('source', params.source);
  if (params.search?.trim()) q.set('search', params.search.trim());
  if (params.overdue) q.set('overdue', 'true');
  const qs = q.toString();
  return authorizedRequest<LeadRecord[]>(`/leads${qs ? `?${qs}` : ''}`);
}

export async function fetchLeadDetail(id: string): Promise<LeadDetailResponse> {
  return authorizedRequest<LeadDetailResponse>(`/leads/${encodeURIComponent(id)}`);
}

export async function createLead(payload: Partial<LeadRecord> & { contact_name: string; force_create?: boolean }): Promise<LeadRecord> {
  return authorizedRequest<LeadRecord>('/leads', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function updateLead(id: string, payload: Partial<LeadRecord>): Promise<LeadRecord> {
  return authorizedRequest<LeadRecord>(`/leads/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}

export async function deleteLead(id: string): Promise<{ deleted: boolean }> {
  return authorizedRequest<{ deleted: boolean }>(`/leads/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  });
}

export async function postLeadMessage(
  id: string,
  payload: { channel: LeadChannel; direction?: 'INBOUND' | 'OUTBOUND' | 'INTERNAL'; body: string },
): Promise<LeadMessage> {
  return authorizedRequest<LeadMessage>(`/leads/${encodeURIComponent(id)}/messages`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function toggleLeadAI(id: string, aiEnabled: boolean, reason?: string): Promise<LeadRecord> {
  return authorizedRequest<LeadRecord>(`/leads/${encodeURIComponent(id)}/ai-toggle`, {
    method: 'POST',
    body: JSON.stringify({ ai_enabled: aiEnabled, reason }),
  });
}

export async function markLeadRead(id: string): Promise<void> {
  await authorizedRequest(`/leads/${encodeURIComponent(id)}/read`, { method: 'POST' });
}

export async function importLeadsCSV(csvText: string): Promise<{ imported: number; skipped_duplicates: number }> {
  return authorizedRequest<{ imported: number; skipped_duplicates: number }>('/leads/import-csv', {
    method: 'POST',
    body: JSON.stringify({ csv: csvText }),
  });
}

export async function exportLeadsCSV(): Promise<void> {
  const { session } = readSession();
  if (!session) throw new Error('Not signed in');
  const res = await fetch(`/api/v1/store/${encodeURIComponent(session.store.slug)}/leads/export-csv`, {
    headers: { Authorization: `Bearer ${session.accessToken}` },
  });
  if (!res.ok) throw new Error(`Export failed (HTTP ${res.status})`);
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `leads-${session.store.slug}.csv`;
  a.click();
  URL.revokeObjectURL(url);
}

export async function fetchSavedReplies(): Promise<SavedReply[]> {
  return authorizedRequest<SavedReply[]>('/leads/saved-replies');
}

export async function createSavedReply(payload: {
  title: string;
  shortcut?: string;
  body: string;
  language?: string;
  category?: string;
}): Promise<SavedReply> {
  return authorizedRequest<SavedReply>('/leads/saved-replies', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function deleteSavedReply(id: string): Promise<void> {
  await authorizedRequest(`/leads/saved-replies/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

export async function fetchLeadSettings(): Promise<LeadAutomationSettings> {
  return authorizedRequest<LeadAutomationSettings>('/leads/settings');
}

export async function updateLeadSettings(payload: LeadAutomationSettings): Promise<LeadAutomationSettings> {
  return authorizedRequest<LeadAutomationSettings>('/leads/settings', {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
}
