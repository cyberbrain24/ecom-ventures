import { authorizedRequest } from './api';

export type ProjectType =
  | 'IT_SOLUTIONS'
  | 'CCTV'
  | 'NETWORK'
  | 'INTERIOR'
  | 'ELECTRICAL'
  | 'SOFTWARE'
  | 'WEBSITE'
  | 'MIXED';

export type ProjectStatus =
  | 'SURVEY'
  | 'PLANNING'
  | 'WORKING'
  | 'TESTING'
  | 'HANDOVER'
  | 'SUPPORT'
  | 'ON_HOLD'
  | 'CANCELLED';

export interface Project {
  id: string;
  project_number: string;
  quote_family_id?: string;
  name: string;
  project_type: ProjectType;
  status: ProjectStatus;
  company_name: string;
  company_address: string;
  site_address: string;
  site_same_as_company: boolean;
  terms: string;
  contract_value: number;
  retention_pct: number;
  start_date?: string;
  deadline?: string;
  handover_date?: string;
  internal_notes?: string;
  portal_enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface ProjectContact {
  id: string;
  name: string;
  designation: string;
  phone: string;
  email: string;
  note: string;
  sort_order: number;
}

export interface ProjectItem {
  id: string;
  line_type: 'MATERIAL' | 'LABOR' | 'SUBCONTRACT' | 'LOGISTICS' | 'OTHER';
  source: 'SUPPLIER' | 'STOCK' | 'SITE_BUY';
  description: string;
  brand: string;
  model: string;
  unit: string;
  qty: number;
  waste_pct: number;
  quoted_unit_price: number;
  cost_unit_price?: number;
  delivered_qty: number;
  billed_qty: number;
  is_variation: boolean;
  variation_status: string;
}

export interface SupplierQuote {
  id: string;
  item_id: string;
  supplier_name: string;
  unit_price: number;
  lead_time_days: number;
  is_chosen: boolean;
  note: string;
}

export interface WorkflowStep {
  number: number;
  key: string;
  label: string;
  done: boolean;
  is_next: boolean;
}

export interface MoneyBar {
  quoted: number;
  estimated_cost: number;
  projected_profit: number;
  projected_margin_pct: number;
  delivered_pct: number;
  invoiced: number;
  realized_profit: number;
  collected: number;
  paid_out: number;
  cash_position: number;
}

export interface ActivityEntry {
  id: string;
  actor_name: string;
  action: string;
  detail: string;
  created_at: string;
}

export type ChallanDirection = 'DELIVERY' | 'RETURN' | 'WASTAGE';
export type MilestoneStage = 'ADVANCE' | 'PROGRESS' | 'HANDOVER' | 'RETENTION';
export type ExpenseCategory =
  | 'CONVEYANCE'
  | 'FOOD'
  | 'ACCOMMODATION'
  | 'WAGES'
  | 'TOOLS'
  | 'LOCAL_BUY'
  | 'OTHER';

export interface PurchaseOrderItem {
  id: string;
  item_id: string;
  description?: string;
  qty: number;
  unit_cost: number;
  line_total: number;
  received_qty: number;
}

export interface PurchaseOrder {
  id: string;
  po_number: string;
  supplier_name: string;
  status: string;
  total_amount: number;
  paid_amount: number;
  expected_date?: string;
  notes: string;
  items: PurchaseOrderItem[];
  created_at: string;
}

export interface ChallanItem {
  id: string;
  item_id: string;
  description?: string;
  qty: number;
  note: string;
}

export interface Challan {
  id: string;
  challan_seq: number;
  challan_number: string;
  direction: ChallanDirection;
  challan_date: string;
  received_by: string;
  vehicle_info: string;
  signed_file_key: string;
  notes: string;
  items: ChallanItem[];
  created_at: string;
}

export interface PaymentMilestone {
  id: string;
  stage: MilestoneStage;
  label: string;
  due_amount: number;
  paid_amount: number;
  due_date?: string;
  invoice_ref: string;
  status: 'PENDING' | 'PARTIAL' | 'PAID';
  notes: string;
}

export interface InstallLog {
  id: string;
  log_date: string;
  headcount: number;
  progress_pct: number;
  work_done: string;
  blocker_note: string;
  photo_keys: string[];
  created_by: string;
}

export interface ProjectExpense {
  id: string;
  category: ExpenseCategory;
  amount: number;
  expense_date: string;
  description: string;
  receipt_key: string;
  status: 'SUBMITTED' | 'VERIFIED' | 'APPROVED' | 'REVERSED';
  submitted_by: string;
  approved_by: string;
  reversed_reason?: string;
}

export interface ProjectFile {
  id: string;
  category: string;
  title: string;
  file_key: string;
  mime_type: string;
  size_bytes: number;
  is_client_visible: boolean;
  uploaded_by: string;
  created_at: string;
}

export interface PortalMessage {
  id: string;
  sender_type: 'CLIENT' | 'STAFF';
  sender_name: string;
  message_type: string;
  body: string;
  created_at: string;
}

export interface ProjectDetail {
  project: Project;
  workflow: WorkflowStep[];
  money_bar: MoneyBar;
  contacts: ProjectContact[];
  items: ProjectItem[];
  quotes: SupplierQuote[] | null;
  purchase_orders: PurchaseOrder[];
  challans: Challan[];
  milestones: PaymentMilestone[];
  install_logs: InstallLog[];
  expenses: ProjectExpense[];
  files: ProjectFile[];
  portal_messages: PortalMessage[];
  activity: ActivityEntry[];
}

export async function fetchProjects(status = ''): Promise<Project[]> {
  const query = status ? `?status=${encodeURIComponent(status)}` : '';
  return authorizedRequest<Project[]>(`/projects${query}`, { method: 'GET' });
}

export async function fetchProjectDetail(id: string): Promise<ProjectDetail> {
  return authorizedRequest<ProjectDetail>(`/projects/${encodeURIComponent(id)}`, { method: 'GET' });
}

export async function createProject(payload: {
  name: string;
  project_type: ProjectType;
  company_name?: string;
  company_address?: string;
  site_address?: string;
  site_same_as_company?: boolean;
  contract_value?: number;
  retention_pct?: number;
  deadline?: string;
}): Promise<Project> {
  return authorizedRequest<Project>('/projects', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function updateProject(id: string, payload: Partial<Project>): Promise<Project> {
  return authorizedRequest<Project>(`/projects/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}

export async function addProjectContact(
  id: string,
  payload: { name: string; designation?: string; phone?: string; email?: string; note?: string }
): Promise<ProjectContact> {
  return authorizedRequest<ProjectContact>(`/projects/${encodeURIComponent(id)}/contacts`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function addProjectItem(
  id: string,
  payload: {
    line_type: ProjectItem['line_type'];
    source: ProjectItem['source'];
    description: string;
    brand?: string;
    model?: string;
    unit?: string;
    qty: number;
    waste_pct?: number;
    quoted_unit_price: number;
    cost_unit_price?: number;
  }
): Promise<ProjectItem> {
  return authorizedRequest<ProjectItem>(`/projects/${encodeURIComponent(id)}/items`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function addSupplierQuote(
  id: string,
  payload: { item_id: string; supplier_name: string; unit_price: number; lead_time_days?: number; note?: string }
): Promise<SupplierQuote> {
  return authorizedRequest<SupplierQuote>(`/projects/${encodeURIComponent(id)}/quotes`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function chooseLowestQuotes(id: string): Promise<{ applied: number }> {
  return authorizedRequest<{ applied: number }>(`/projects/${encodeURIComponent(id)}/quotes/choose-lowest`, {
    method: 'POST',
  });
}

export async function createPurchaseOrder(
  id: string,
  payload: {
    supplier_name: string;
    expected_date?: string;
    notes?: string;
    manager_override?: boolean;
    items: { item_id: string; qty: number; unit_cost: number }[];
  }
): Promise<PurchaseOrder> {
  return authorizedRequest<PurchaseOrder>(`/projects/${encodeURIComponent(id)}/purchase-orders`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function createChallan(
  id: string,
  payload: {
    direction: ChallanDirection;
    challan_date?: string;
    received_by?: string;
    vehicle_info?: string;
    signed_file_key?: string;
    notes?: string;
    manager_override?: boolean;
    items: { item_id: string; qty: number; note?: string }[];
  }
): Promise<Challan> {
  return authorizedRequest<Challan>(`/projects/${encodeURIComponent(id)}/challans`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function createMilestone(
  id: string,
  payload: {
    stage: MilestoneStage;
    label: string;
    due_amount: number;
    due_date?: string;
    invoice_ref?: string;
    notes?: string;
  }
): Promise<PaymentMilestone> {
  return authorizedRequest<PaymentMilestone>(`/projects/${encodeURIComponent(id)}/milestones`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function recordMilestonePayment(
  id: string,
  milestoneId: string,
  payload: { amount: number; invoice_ref?: string; notes?: string }
): Promise<PaymentMilestone> {
  return authorizedRequest<PaymentMilestone>(
    `/projects/${encodeURIComponent(id)}/milestones/${encodeURIComponent(milestoneId)}/payments`,
    { method: 'POST', body: JSON.stringify(payload) }
  );
}

export async function upsertInstallLog(
  id: string,
  payload: {
    log_date: string;
    headcount: number;
    progress_pct: number;
    work_done?: string;
    blocker_note?: string;
    manager_override?: boolean;
  }
): Promise<InstallLog> {
  return authorizedRequest<InstallLog>(`/projects/${encodeURIComponent(id)}/install-logs`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
}

export async function createExpense(
  id: string,
  payload: {
    category: ExpenseCategory;
    amount: number;
    expense_date?: string;
    description?: string;
    receipt_key?: string;
  }
): Promise<ProjectExpense> {
  return authorizedRequest<ProjectExpense>(`/projects/${encodeURIComponent(id)}/expenses`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function approveExpense(id: string, expenseId: string): Promise<ProjectExpense> {
  return authorizedRequest<ProjectExpense>(
    `/projects/${encodeURIComponent(id)}/expenses/${encodeURIComponent(expenseId)}/approve`,
    { method: 'POST' }
  );
}

export async function reverseExpense(
  id: string,
  expenseId: string,
  reason: string
): Promise<ProjectExpense> {
  return authorizedRequest<ProjectExpense>(
    `/projects/${encodeURIComponent(id)}/expenses/${encodeURIComponent(expenseId)}/reverse`,
    { method: 'POST', body: JSON.stringify({ reason }) }
  );
}

export async function addProjectFile(
  id: string,
  payload: {
    category: string;
    title: string;
    file_key: string;
    is_client_visible: boolean;
  }
): Promise<ProjectFile> {
  return authorizedRequest<ProjectFile>(`/projects/${encodeURIComponent(id)}/files`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function deleteProjectFile(id: string, fileId: string): Promise<void> {
  await authorizedRequest<{ deleted: boolean }>(
    `/projects/${encodeURIComponent(id)}/files/${encodeURIComponent(fileId)}`,
    { method: 'DELETE' }
  );
}

export async function configureProjectPortal(
  id: string,
  payload: { enabled: boolean; pin?: string }
): Promise<void> {
  await authorizedRequest<{ updated: boolean }>(`/projects/${encodeURIComponent(id)}/portal`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
}

export async function postStaffPortalMessage(
  id: string,
  body: string
): Promise<PortalMessage> {
  return authorizedRequest<PortalMessage>(`/projects/${encodeURIComponent(id)}/portal/messages`, {
    method: 'POST',
    body: JSON.stringify({ body }),
  });
}

export async function createProjectHandoverSLA(
  projectId: string,
  payload: {
    handover_date?: string;
    included_visits?: number;
    response_sla_hours?: number;
    notes?: string;
  }
): Promise<{ contract: { id: string; contract_number: string; start_date: string; end_date: string } }> {
  return authorizedRequest(`/services/projects/${encodeURIComponent(projectId)}/handover-sla`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}
