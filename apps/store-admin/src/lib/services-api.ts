import { authorizedRequest } from './api';

export type ServiceType =
  | 'IT_SUPPORT'
  | 'CCTV'
  | 'NETWORK'
  | 'ELECTRICAL'
  | 'INTERIOR'
  | 'SOFTWARE'
  | 'MIXED';

export type AMCStatus =
  | 'DRAFT'
  | 'ACTIVE'
  | 'EXPIRING_SOON'
  | 'EXPIRED'
  | 'RENEWED'
  | 'CANCELLED';

export type VisitType =
  | 'SURVEY'
  | 'INSTALL'
  | 'PM_AMC'
  | 'SLA_CALL'
  | 'REPAIR'
  | 'HANDOVER'
  | 'INSPECTION';

export type TicketPriority = 'LOW' | 'MEDIUM' | 'HIGH' | 'URGENT';

export interface AMCContract {
  id: string;
  contract_number: string;
  project_id?: string;
  company_name: string;
  site_address: string;
  service_type: ServiceType;
  status: AMCStatus;
  is_warranty_sla: boolean;
  billing_cycle: string;
  contract_value: number;
  included_visits: number;
  response_sla_hours: number;
  start_date: string;
  end_date: string;
  notes: string;
}

export interface SiteVisit {
  id: string;
  visit_number: string;
  visit_type: VisitType;
  project_id?: string;
  amc_id?: string;
  amc_slot_id?: string;
  ticket_id?: string;
  assigned_staff_name: string;
  site_address: string;
  scheduled_date: string;
  status: string;
  findings: string;
  work_done: string;
  customer_signed_by: string;
}

export interface SupportTicket {
  id: string;
  ticket_number: string;
  project_id?: string;
  amc_id?: string;
  serial_number: string;
  subject: string;
  description: string;
  priority: TicketPriority;
  status: string;
  customer_name: string;
  customer_phone: string;
  assigned_staff_name: string;
  sla_due_at?: string;
  resolution_note: string;
}

export async function fetchContracts(status = ''): Promise<AMCContract[]> {
  const q = status ? `?status=${encodeURIComponent(status)}` : '';
  return authorizedRequest<AMCContract[]>(`/services/contracts${q}`, { method: 'GET' });
}

export async function createContract(payload: {
  company_name: string;
  site_address?: string;
  service_type: ServiceType;
  billing_cycle?: string;
  contract_value?: number;
  included_visits?: number;
  response_sla_hours?: number;
  start_date: string;
  end_date: string;
  notes?: string;
}): Promise<{ contract: AMCContract }> {
  return authorizedRequest<{ contract: AMCContract }>('/services/contracts', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function fetchVisits(status = ''): Promise<SiteVisit[]> {
  const q = status ? `?status=${encodeURIComponent(status)}` : '';
  return authorizedRequest<SiteVisit[]>(`/services/visits${q}`, { method: 'GET' });
}

export async function createVisit(payload: {
  visit_type: VisitType;
  amc_id?: string;
  assigned_staff_name?: string;
  site_address?: string;
  scheduled_date: string;
}): Promise<SiteVisit> {
  return authorizedRequest<SiteVisit>('/services/visits', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function completeVisit(
  id: string,
  payload: { findings?: string; work_done?: string; customer_signed_by?: string }
): Promise<SiteVisit> {
  return authorizedRequest<SiteVisit>(`/services/visits/${encodeURIComponent(id)}/complete`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function fetchTickets(status = ''): Promise<SupportTicket[]> {
  const q = status ? `?status=${encodeURIComponent(status)}` : '';
  return authorizedRequest<SupportTicket[]>(`/services/tickets${q}`, { method: 'GET' });
}

export async function createTicket(payload: {
  subject: string;
  serial_number?: string;
  priority: TicketPriority;
  customer_name?: string;
  customer_phone?: string;
  description?: string;
}): Promise<SupportTicket> {
  return authorizedRequest<SupportTicket>('/services/tickets', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function updateTicket(
  id: string,
  payload: { status?: string; resolution_note?: string }
): Promise<SupportTicket> {
  return authorizedRequest<SupportTicket>(`/services/tickets/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}
