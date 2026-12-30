import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Briefcase,
  Plus,
  ArrowLeft,
  CheckCircle2,
  Sparkles,
  Search,
  Printer,
  Pencil,
  ShieldCheck,
  LayoutDashboard,
  ListChecks,
  Truck,
  HardHat,
  Receipt,
  Lock,
  Clock,
} from 'lucide-react';
import { StoreBrand } from '../types/store';
import {
  Project,
  ProjectDetail,
  ProjectItem,
  ProjectStatus,
  ProjectType,
  addProjectContact,
  addProjectItem,
  addSupplierQuote,
  chooseLowestQuotes,
  createProject,
  createProjectHandoverSLA,
  fetchProjectDetail,
  fetchProjects,
  updateProject,
} from '../lib/projects-api';
import { printProjectBOQ } from '../lib/projects-print';
import { describeError, formatMoney } from '../lib/format';
import { ProjectsM2Tabs } from './ProjectsM2Tabs';

interface ProjectsViewProps {
  currentStore: StoreBrand;
}

type DetailTab = 'overview' | 'boq' | 'procurement' | 'field' | 'milestones' | 'portal';

const PROJECT_TYPES: ProjectType[] = [
  'IT_SOLUTIONS',
  'CCTV',
  'NETWORK',
  'INTERIOR',
  'ELECTRICAL',
  'SOFTWARE',
  'WEBSITE',
  'MIXED',
];

const PROJECT_STATUSES: ProjectStatus[] = [
  'SURVEY',
  'PLANNING',
  'WORKING',
  'TESTING',
  'HANDOVER',
  'SUPPORT',
  'ON_HOLD',
  'CANCELLED',
];

function isDeadlineOverdue(deadline?: string, status?: ProjectStatus): boolean {
  if (!deadline || status === 'HANDOVER' || status === 'SUPPORT' || status === 'CANCELLED') return false;
  return deadline < new Date().toISOString().slice(0, 10);
}

export const ProjectsView: React.FC<ProjectsViewProps> = ({ currentStore }) => {
  const [projects, setProjects] = useState<Project[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [detail, setDetail] = useState<ProjectDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [detailTab, setDetailTab] = useState<DetailTab>('overview');

  // List filters
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [typeFilter, setTypeFilter] = useState<string>('ALL');

  // Create modal
  const [showCreate, setShowCreate] = useState(false);
  const [newName, setNewName] = useState('');
  const [newType, setNewType] = useState<ProjectType>('IT_SOLUTIONS');
  const [newCompany, setNewCompany] = useState('');
  const [newAddress, setNewAddress] = useState('');
  const [newContractValue, setNewContractValue] = useState('');
  const [newRetention, setNewRetention] = useState('5');
  const [newDeadline, setNewDeadline] = useState('');

  // Edit plan modal
  const [showEditPlan, setShowEditPlan] = useState(false);
  const [editCompany, setEditCompany] = useState('');
  const [editOfficeAddr, setEditOfficeAddr] = useState('');
  const [editSiteAddr, setEditSiteAddr] = useState('');
  const [editContractVal, setEditContractVal] = useState('0');
  const [editRetention, setEditRetention] = useState('5');
  const [editStart, setEditStart] = useState('');
  const [editDeadline, setEditDeadline] = useState('');
  const [editTerms, setEditTerms] = useState('');
  const [editInternal, setEditInternal] = useState('');

  // Handover -> 6m SLA modal
  const [showHandoverModal, setShowHandoverModal] = useState(false);
  const [slaDate, setSlaDate] = useState(new Date().toISOString().slice(0, 10));
  const [slaVisits, setSlaVisits] = useState('2');
  const [slaHours, setSlaHours] = useState('24');
  const [slaNotes, setSlaNotes] = useState('');

  // Contact form
  const [contactName, setContactName] = useState('');
  const [contactDesig, setContactDesig] = useState('');
  const [contactPhone, setContactPhone] = useState('');

  // BOQ item form
  const [itemLineType, setItemLineType] = useState<ProjectItem['line_type']>('MATERIAL');
  const [itemSource, setItemSource] = useState<ProjectItem['source']>('SUPPLIER');
  const [itemDesc, setItemDesc] = useState('');
  const [itemBrand, setItemBrand] = useState('');
  const [itemModel, setItemModel] = useState('');
  const [itemUnit, setItemUnit] = useState('pcs');
  const [itemQty, setItemQty] = useState('1');
  const [itemWaste, setItemWaste] = useState('0');
  const [itemQuoted, setItemQuoted] = useState('0');
  const [itemCost, setItemCost] = useState('0');

  // Quote form
  const [quoteItemId, setQuoteItemId] = useState('');
  const [quoteSupplier, setQuoteSupplier] = useState('');
  const [quotePrice, setQuotePrice] = useState('');
  const [quoteLeadDays, setQuoteLeadDays] = useState('2');

  const loadList = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const list = await fetchProjects();
      setProjects(Array.isArray(list) ? list : []);
    } catch (err) {
      setError(describeError(err));
    } finally {
      setLoading(false);
    }
  }, []);

  const loadDetail = useCallback(async (id: string) => {
    setError(null);
    try {
      const res = await fetchProjectDetail(id);
      setDetail(res);
      if (res.items.length > 0 && !quoteItemId) {
        setQuoteItemId(res.items[0].id);
      }
    } catch (err) {
      setError(describeError(err));
    }
  }, [quoteItemId]);

  useEffect(() => {
    void loadList();
  }, [loadList]);

  useEffect(() => {
    if (selectedId) {
      void loadDetail(selectedId);
    } else {
      setDetail(null);
    }
  }, [selectedId, loadDetail]);

  const filteredProjects = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return projects.filter((p) => {
      if (statusFilter !== 'ALL' && p.status !== statusFilter) return false;
      if (typeFilter !== 'ALL' && p.project_type !== typeFilter) return false;
      if (q && !(`${p.project_number} ${p.name} ${p.company_name} ${p.site_address}`.toLowerCase().includes(q))) {
        return false;
      }
      return true;
    });
  }, [projects, searchQuery, statusFilter, typeFilter]);

  const listStats = useMemo(() => {
    const active = projects.filter((p) => ['SURVEY', 'PLANNING', 'WORKING', 'TESTING'].includes(p.status)).length;
    const support = projects.filter((p) => p.status === 'HANDOVER' || p.status === 'SUPPORT').length;
    const contractSum = projects.filter((p) => p.status !== 'CANCELLED').reduce((s, p) => s + p.contract_value, 0);
    const overdue = projects.filter((p) => isDeadlineOverdue(p.deadline, p.status)).length;
    return { active, support, contractSum, overdue };
  }, [projects]);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newName.trim()) return;
    setError(null);
    try {
      const created = await createProject({
        name: newName.trim(),
        project_type: newType,
        company_name: newCompany.trim(),
        company_address: newAddress.trim(),
        site_same_as_company: true,
        contract_value: newContractValue ? Number(newContractValue) : 0,
        retention_pct: newRetention ? Number(newRetention) : 5,
        deadline: newDeadline || undefined,
      });
      setShowCreate(false);
      setNewName('');
      setNewCompany('');
      setNewAddress('');
      setNewContractValue('');
      setNewDeadline('');
      await loadList();
      setSelectedId(created.id);
      setDetailTab('overview');
    } catch (err) {
      setError(describeError(err));
    }
  };

  const openEditPlan = (p: Project) => {
    setEditCompany(p.company_name);
    setEditOfficeAddr(p.company_address);
    setEditSiteAddr(p.site_address);
    setEditContractVal(String(p.contract_value));
    setEditRetention(String(p.retention_pct));
    setEditStart(p.start_date ?? '');
    setEditDeadline(p.deadline ?? '');
    setEditTerms(p.terms);
    setEditInternal(p.internal_notes ?? '');
    setShowEditPlan(true);
  };

  const handleSavePlan = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId) return;
    setError(null);
    try {
      await updateProject(selectedId, {
        company_name: editCompany.trim(),
        company_address: editOfficeAddr.trim(),
        site_address: editSiteAddr.trim(),
        site_same_as_company: editOfficeAddr.trim() === editSiteAddr.trim(),
        contract_value: Number(editContractVal) || 0,
        retention_pct: Number(editRetention) || 0,
        start_date: editStart || undefined,
        deadline: editDeadline || undefined,
        terms: editTerms,
        internal_notes: editInternal,
      });
      setShowEditPlan(false);
      setNotice('Project plan & terms updated.');
      await loadDetail(selectedId);
      await loadList();
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleStatusChange = async (status: ProjectStatus) => {
    if (!selectedId) return;
    setError(null);
    try {
      await updateProject(selectedId, { status });
      setNotice(`Project status changed to ${status}.`);
      await loadDetail(selectedId);
      await loadList();
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleHandoverSLA = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId) return;
    setError(null);
    try {
      const res = await createProjectHandoverSLA(selectedId, {
        handover_date: slaDate || undefined,
        included_visits: Number(slaVisits) || 2,
        response_sla_hours: Number(slaHours) || 24,
        notes: slaNotes.trim() || undefined,
      });
      setShowHandoverModal(false);
      setNotice(`Handover completed! 6-month SLA created: ${res.contract.contract_number} (${res.contract.start_date} → ${res.contract.end_date}).`);
      await loadDetail(selectedId);
      await loadList();
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleAddContact = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId || !contactName.trim()) return;
    try {
      await addProjectContact(selectedId, {
        name: contactName.trim(),
        designation: contactDesig.trim(),
        phone: contactPhone.trim(),
      });
      setContactName('');
      setContactDesig('');
      setContactPhone('');
      await loadDetail(selectedId);
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleAddItem = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId || !itemDesc.trim()) return;
    try {
      await addProjectItem(selectedId, {
        line_type: itemLineType,
        source: itemSource,
        description: itemDesc.trim(),
        brand: itemBrand.trim(),
        model: itemModel.trim(),
        unit: itemUnit.trim() || 'pcs',
        qty: Number(itemQty) || 1,
        waste_pct: Number(itemWaste) || 0,
        quoted_unit_price: Number(itemQuoted) || 0,
        cost_unit_price: Number(itemCost) || 0,
      });
      setItemDesc('');
      setItemBrand('');
      setItemModel('');
      setItemQty('1');
      setItemWaste('0');
      setItemQuoted('0');
      setItemCost('0');
      await loadDetail(selectedId);
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleAddQuote = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId || !quoteItemId || !quoteSupplier.trim() || !quotePrice) return;
    try {
      await addSupplierQuote(selectedId, {
        item_id: quoteItemId,
        supplier_name: quoteSupplier.trim(),
        unit_price: Number(quotePrice),
        lead_time_days: Number(quoteLeadDays) || 0,
      });
      setQuoteSupplier('');
      setQuotePrice('');
      await loadDetail(selectedId);
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleChooseLowest = async () => {
    if (!selectedId) return;
    try {
      const res = await chooseLowestQuotes(selectedId);
      setNotice(`Applied lowest supplier quotes to ${res.applied} BOQ item(s).`);
      await loadDetail(selectedId);
    } catch (err) {
      setError(describeError(err));
    }
  };

  if (selectedId && detail) {
    const { project, workflow, money_bar, contacts, items, quotes, purchase_orders, challans, install_logs, expenses, milestones, files, portal_messages, activity } = detail;
    const itemNameById = new Map(items.map((it) => [it.id, it.description]));
    const overdue = isDeadlineOverdue(project.deadline, project.status);

    const tabs: { key: DetailTab; label: string; icon: React.ReactNode; count?: number }[] = [
      { key: 'overview', label: 'Overview', icon: <LayoutDashboard size={13} /> },
      { key: 'boq', label: 'BOQ & Quotes', icon: <ListChecks size={13} />, count: items.length },
      { key: 'procurement', label: 'POs & Challans', icon: <Truck size={13} />, count: purchase_orders.length + challans.length },
      { key: 'field', label: 'Install & Expenses', icon: <HardHat size={13} />, count: install_logs.length + expenses.length },
      { key: 'milestones', label: 'Milestones & Files', icon: <Receipt size={13} />, count: milestones.length + files.length },
      { key: 'portal', label: 'Client Portal', icon: <Lock size={13} />, count: portal_messages.length },
    ];

    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
        {/* Enterprise Header */}
        <div className="card" style={{ padding: '14px 16px' }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: '12px' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
              <button className="btn btn-secondary btn-sm" onClick={() => { setSelectedId(null); setNotice(null); }}>
                <ArrowLeft size={14} /> All Projects
              </button>
              <div>
                <div style={{ display: 'flex', alignItems: 'center', gap: '8px', flexWrap: 'wrap' }}>
                  <h1 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 800 }}>{project.name}</h1>
                  <span className="badge badge-outline">{project.project_type}</span>
                  {overdue && <span className="badge badge-pending">OVERDUE</span>}
                </div>
                <div style={{ fontSize: '0.76rem', color: 'var(--text-muted)', fontFamily: 'var(--font-mono)', marginTop: '2px' }}>
                  {project.project_number} · {project.company_name || 'No company set'} {project.deadline ? `· Due ${project.deadline}` : ''}
                </div>
              </div>
            </div>

            <div style={{ display: 'flex', alignItems: 'center', gap: '8px', flexWrap: 'wrap' }}>
              <select
                className="form-select"
                style={{ width: '138px', fontWeight: 700 }}
                aria-label="Project status"
                value={project.status}
                onChange={(e) => void handleStatusChange(e.target.value as ProjectStatus)}
              >
                {PROJECT_STATUSES.map((st) => <option key={st} value={st}>{st}</option>)}
              </select>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEditPlan(project)}>
                <Pencil size={13} /> Edit Plan
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => printProjectBOQ(currentStore.name, currentStore.currency, project, contacts, items)}
              >
                <Printer size={13} /> Print BOQ
              </button>
              {project.status !== 'SUPPORT' && project.status !== 'CANCELLED' && (
                <button type="button" className="btn btn-primary btn-sm" onClick={() => setShowHandoverModal(true)}>
                  <ShieldCheck size={13} /> Handover → 6m SLA
                </button>
              )}
            </div>
          </div>

          {/* Clean Icon Tab Bar */}
          <div style={{ display: 'flex', gap: '4px', flexWrap: 'wrap', borderTop: '1px solid var(--border)', marginTop: '12px', paddingTop: '10px' }}>
            {tabs.map((t) => {
              const active = detailTab === t.key;
              return (
                <button
                  key={t.key}
                  type="button"
                  onClick={() => setDetailTab(t.key)}
                  style={{
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: '6px',
                    padding: '7px 12px',
                    borderRadius: '6px',
                    border: active ? '1px solid var(--primary)' : '1px solid transparent',
                    background: active ? 'var(--primary-light)' : 'transparent',
                    color: active ? 'var(--primary)' : 'var(--text-main)',
                    fontWeight: active ? 700 : 600,
                    fontSize: '0.8rem',
                    cursor: 'pointer',
                  }}
                >
                  {t.icon}
                  <span>{t.label}</span>
                  {typeof t.count === 'number' && (
                    <span style={{ fontSize: '0.7rem', padding: '1px 6px', borderRadius: '999px', background: active ? '#ffffff' : '#f1f5f9', fontWeight: 700 }}>
                      {t.count}
                    </span>
                  )}
                </button>
              );
            })}
          </div>
        </div>

        {error && <div className="notice notice-error" role="alert">{error}</div>}
        {notice && <div className="notice notice-success">{notice}</div>}

        {detailTab === 'overview' && (
          <>
            {/* 3-Number Money Bar */}
            <div className="stats-grid" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))' }}>
              <div className="stat-card">
                <div>
                  <div className="stat-label">BOQ Quoted</div>
                  <div className="stat-val">{formatMoney(currentStore.currency, money_bar.quoted)}</div>
                  <div className="stat-sub">Contract: {formatMoney(currentStore.currency, project.contract_value)}</div>
                </div>
              </div>
              <div className="stat-card">
                <div>
                  <div className="stat-label">Projected Profit</div>
                  <div className="stat-val">{formatMoney(currentStore.currency, money_bar.projected_profit)}</div>
                  <div className="stat-sub">{money_bar.projected_margin_pct.toFixed(1)}% margin · Cost {formatMoney(currentStore.currency, money_bar.estimated_cost)}</div>
                </div>
              </div>
              <div className="stat-card">
                <div>
                  <div className="stat-label">Realized Profit</div>
                  <div className="stat-val">{formatMoney(currentStore.currency, money_bar.realized_profit)}</div>
                  <div className="stat-sub">Invoiced: {formatMoney(currentStore.currency, money_bar.invoiced)}</div>
                </div>
              </div>
              <div className="stat-card">
                <div style={{ width: '100%' }}>
                  <div className="stat-label">Cash Position</div>
                  <div className="stat-val">{formatMoney(currentStore.currency, money_bar.cash_position)}</div>
                  <div className="stat-sub">Delivered: {money_bar.delivered_pct.toFixed(0)}% · Collected: {formatMoney(currentStore.currency, money_bar.collected)}</div>
                  <div style={{ height: '5px', background: '#e5e7eb', borderRadius: '999px', marginTop: '6px', overflow: 'hidden' }}>
                    <div style={{ width: `${money_bar.delivered_pct}%`, height: '100%', background: 'var(--primary)' }} />
                  </div>
                </div>
              </div>
            </div>

            {/* 8-Step Guided Workflow */}
            <div className="card">
              <div className="card-header">
                <div className="card-title">8-Step Project Delivery Workflow</div>
                <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>
                  {workflow.filter((w) => w.done).length} / 8 steps completed
                </span>
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(145px, 1fr))', gap: '8px' }}>
                {workflow.map((step) => (
                  <div
                    key={step.key}
                    style={{
                      padding: '10px',
                      borderRadius: '6px',
                      border: step.is_next ? '2px solid var(--primary)' : '1px solid var(--border)',
                      background: step.done ? 'var(--primary-light)' : '#ffffff',
                    }}
                  >
                    <div style={{ fontSize: '0.67rem', fontWeight: 700, color: step.is_next ? 'var(--primary)' : 'var(--text-muted)' }}>
                      STEP {step.number} {step.is_next ? '· NEXT' : ''}
                    </div>
                    <div style={{ fontSize: '0.8rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '5px', marginTop: '3px' }}>
                      {step.done && <CheckCircle2 size={13} />}
                      <span>{step.label}</span>
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: '14px' }}>
              {/* Plan & Site Summary */}
              <div className="card">
                <div className="card-header">
                  <div className="card-title">Site &amp; Contract Summary</div>
                  <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEditPlan(project)}>
                    <Pencil size={12} /> Edit
                  </button>
                </div>
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '8px', fontSize: '0.82rem' }}>
                  <div><div className="stat-label">Office Address</div><div>{project.company_address || '—'}</div></div>
                  <div><div className="stat-label">Site Address</div><div>{project.site_address || '—'}</div></div>
                  <div><div className="stat-label">Retention Hold</div><div>{project.retention_pct}%</div></div>
                  <div><div className="stat-label">Timeline</div><div>{project.start_date || '—'} → {project.deadline || '—'}</div></div>
                </div>
                {project.terms && (
                  <div style={{ marginTop: '10px', paddingTop: '8px', borderTop: '1px solid var(--border)', fontSize: '0.8rem', whiteSpace: 'pre-wrap' }}>
                    <div className="stat-label">Terms &amp; Conditions</div>
                    {project.terms}
                  </div>
                )}
              </div>

              {/* Contacts */}
              <div className="card">
                <div className="card-header">
                  <div className="card-title">Client Contacts ({contacts.length})</div>
                </div>
                <form onSubmit={(e) => void handleAddContact(e)} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '8px', marginBottom: '10px' }}>
                  <input className="form-input" placeholder="Contact name" value={contactName} onChange={(e) => setContactName(e.target.value)} required />
                  <input className="form-input" placeholder="Designation" value={contactDesig} onChange={(e) => setContactDesig(e.target.value)} />
                  <input className="form-input" placeholder="Phone number" value={contactPhone} onChange={(e) => setContactPhone(e.target.value)} />
                  <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Add Contact</button>
                </form>
                <div style={{ display: 'flex', flexDirection: 'column', gap: '6px' }}>
                  {contacts.map((c) => (
                    <div key={c.id} style={{ padding: '7px 10px', border: '1px solid var(--border)', borderRadius: '6px', fontSize: '0.82rem', display: 'flex', justifyContent: 'space-between' }}>
                      <span><strong>{c.name}</strong>{c.designation ? ` · ${c.designation}` : ''}</span>
                      <span className="mono">{c.phone || '—'}</span>
                    </div>
                  ))}
                  {contacts.length === 0 && <div className="notice-empty">No contacts added yet.</div>}
                </div>
              </div>
            </div>

            {/* Audit Timeline */}
            <div className="card">
              <div className="card-header">
                <div className="card-title" style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
                  <Clock size={14} /> Project Activity Audit ({activity.length})
                </div>
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', maxHeight: '260px', overflowY: 'auto' }}>
                {activity.slice(0, 20).map((a) => (
                  <div key={a.id} style={{ display: 'flex', justifyContent: 'space-between', gap: '10px', padding: '6px 8px', borderBottom: '1px solid var(--border)', fontSize: '0.8rem' }}>
                    <span><strong>{a.action}</strong> — {a.detail}</span>
                    <span style={{ color: 'var(--text-muted)', whiteSpace: 'nowrap', fontSize: '0.72rem' }}>
                      {a.actor_name || 'System'} · {new Date(a.created_at).toLocaleString()}
                    </span>
                  </div>
                ))}
                {activity.length === 0 && <div className="notice-empty">No activity logged yet.</div>}
              </div>
            </div>
          </>
        )}

        {detailTab === 'boq' && (
          <>
            <div className="card">
              <div className="card-header">
                <div className="card-title">BOQ &amp; Client Requirements ({items.length})</div>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => printProjectBOQ(currentStore.name, currentStore.currency, project, contacts, items)}
                >
                  <Printer size={13} /> Print Quotation / BOQ
                </button>
              </div>
              <form
                onSubmit={(e) => void handleAddItem(e)}
                style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(130px, 1fr))', gap: '8px', marginBottom: '14px', alignItems: 'end' }}
              >
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Category</label>
                  <select className="form-select" value={itemLineType} onChange={(e) => setItemLineType(e.target.value as ProjectItem['line_type'])}>
                    <option value="MATERIAL">MATERIAL</option>
                    <option value="LABOR">LABOR</option>
                    <option value="SUBCONTRACT">SUBCONTRACT</option>
                    <option value="LOGISTICS">LOGISTICS</option>
                    <option value="OTHER">OTHER</option>
                  </select>
                </div>
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Source</label>
                  <select className="form-select" value={itemSource} onChange={(e) => setItemSource(e.target.value as ProjectItem['source'])}>
                    <option value="SUPPLIER">SUPPLIER</option>
                    <option value="STOCK">STOCK</option>
                    <option value="SITE_BUY">SITE_BUY</option>
                  </select>
                </div>
                <div className="form-group" style={{ margin: 0, gridColumn: 'span 2' }}>
                  <label className="form-label">Description</label>
                  <input className="form-input" placeholder="e.g. Hikvision 4MP Dome IP Camera" value={itemDesc} onChange={(e) => setItemDesc(e.target.value)} required />
                </div>
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Brand</label>
                  <input className="form-input" placeholder="Hikvision" value={itemBrand} onChange={(e) => setItemBrand(e.target.value)} />
                </div>
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Model</label>
                  <input className="form-input" placeholder="DS-2CD1143" value={itemModel} onChange={(e) => setItemModel(e.target.value)} />
                </div>
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Unit</label>
                  <input className="form-input" placeholder="pcs / meter" value={itemUnit} onChange={(e) => setItemUnit(e.target.value)} />
                </div>
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Qty</label>
                  <input className="form-input" type="number" min="0.01" step="0.01" value={itemQty} onChange={(e) => setItemQty(e.target.value)} />
                </div>
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Waste %</label>
                  <input className="form-input" type="number" min="0" max="100" step="0.5" value={itemWaste} onChange={(e) => setItemWaste(e.target.value)} />
                </div>
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Quoted Unit</label>
                  <input className="form-input" type="number" min="0" step="0.01" value={itemQuoted} onChange={(e) => setItemQuoted(e.target.value)} />
                </div>
                <div className="form-group" style={{ margin: 0 }}>
                  <label className="form-label">Cost Unit</label>
                  <input className="form-input" type="number" min="0" step="0.01" value={itemCost} onChange={(e) => setItemCost(e.target.value)} />
                </div>
                <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
                  <Plus size={13} /> Add Line
                </button>
              </form>
              <div className="table-container">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Description &amp; Spec</th>
                      <th>Type / Source</th>
                      <th>Qty</th>
                      <th>Quoted Total</th>
                      <th>Cost Unit</th>
                      <th>Delivered</th>
                    </tr>
                  </thead>
                  <tbody>
                    {items.map((it) => (
                      <tr key={it.id}>
                        <td>
                          <div style={{ fontWeight: 700 }}>{it.description}</div>
                          {(it.brand || it.model) && (
                            <div style={{ fontSize: '0.73rem', color: 'var(--text-muted)' }}>
                              {[it.brand, it.model].filter(Boolean).join(' · ')}
                            </div>
                          )}
                        </td>
                        <td>
                          <span className="badge badge-outline">{it.line_type}</span>{' '}
                          <span style={{ fontSize: '0.7rem', color: 'var(--text-muted)' }}>{it.source}</span>
                        </td>
                        <td>{it.qty} {it.unit}{it.waste_pct > 0 ? ` (+${it.waste_pct}%)` : ''}</td>
                        <td style={{ fontWeight: 700 }}>{formatMoney(currentStore.currency, it.qty * it.quoted_unit_price)}</td>
                        <td>{formatMoney(currentStore.currency, it.cost_unit_price ?? 0)}</td>
                        <td>{it.delivered_qty} / {it.qty}</td>
                      </tr>
                    ))}
                    {items.length === 0 && (
                      <tr><td colSpan={6} className="notice-empty">No BOQ items yet.</td></tr>
                    )}
                  </tbody>
                </table>
              </div>
            </div>

            {quotes !== null && (
              <div className="card">
                <div className="card-header">
                  <div className="card-title">Supplier Price Comparison Matrix ({quotes.length})</div>
                  <button className="btn btn-secondary btn-sm" onClick={() => void handleChooseLowest()}>
                    <Sparkles size={13} /> Auto-Pick Lowest All
                  </button>
                </div>
                <form
                  onSubmit={(e) => void handleAddQuote(e)}
                  style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
                >
                  <div className="form-group" style={{ margin: 0 }}>
                    <label className="form-label">BOQ Item</label>
                    <select className="form-select" value={quoteItemId} onChange={(e) => setQuoteItemId(e.target.value)} required>
                      <option value="">Select item...</option>
                      {items.map((it) => <option key={it.id} value={it.id}>{it.description}</option>)}
                    </select>
                  </div>
                  <div className="form-group" style={{ margin: 0 }}>
                    <label className="form-label">Supplier Name</label>
                    <input className="form-input" placeholder="e.g. Tech Land BD" value={quoteSupplier} onChange={(e) => setQuoteSupplier(e.target.value)} required />
                  </div>
                  <div className="form-group" style={{ margin: 0 }}>
                    <label className="form-label">Unit Price</label>
                    <input className="form-input" type="number" min="0" step="0.01" placeholder="0.00" value={quotePrice} onChange={(e) => setQuotePrice(e.target.value)} required />
                  </div>
                  <div className="form-group" style={{ margin: 0 }}>
                    <label className="form-label">Lead Time (Days)</label>
                    <input className="form-input" type="number" min="0" value={quoteLeadDays} onChange={(e) => setQuoteLeadDays(e.target.value)} />
                  </div>
                  <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
                    <Plus size={13} /> Add Quote
                  </button>
                </form>
                <div className="table-container">
                  <table className="data-table">
                    <thead>
                      <tr><th>BOQ Item</th><th>Supplier</th><th>Unit Price</th><th>Lead Time</th><th>Status</th></tr>
                    </thead>
                    <tbody>
                      {quotes.map((q) => (
                        <tr key={q.id}>
                          <td style={{ fontWeight: 600 }}>{itemNameById.get(q.item_id) || 'BOQ Item'}</td>
                          <td>{q.supplier_name}</td>
                          <td style={{ fontWeight: 700 }}>{formatMoney(currentStore.currency, q.unit_price)}</td>
                          <td>{q.lead_time_days}d</td>
                          <td>{q.is_chosen ? <span className="badge badge-active">Chosen</span> : <span className="badge badge-outline">Offer</span>}</td>
                        </tr>
                      ))}
                      {quotes.length === 0 && (
                        <tr><td colSpan={5} className="notice-empty">No supplier quotes recorded yet.</td></tr>
                      )}
                    </tbody>
                  </table>
                </div>
              </div>
            )}
          </>
        )}

        {(detailTab === 'procurement' || detailTab === 'field' || detailTab === 'milestones' || detailTab === 'portal') && (
          <ProjectsM2Tabs
            currentStore={currentStore}
            detail={detail}
            activeTab={detailTab}
            onRefresh={() => loadDetail(selectedId)}
            onError={setError}
          />
        )}

        {/* Edit Plan Modal */}
        {showEditPlan && (
          <div className="modal-overlay" role="dialog" aria-modal="true" style={{ zIndex: 1000 }}>
            <form className="modal-content" onSubmit={(e) => void handleSavePlan(e)} style={{ maxWidth: '580px', background: '#ffffff' }}>
              <div className="modal-header"><h3 style={{ margin: 0 }}>Edit Project Plan &amp; Terms</h3></div>
              <div className="form-grid">
                <div className="form-group">
                  <label className="form-label">Company Name</label>
                  <input className="form-input" value={editCompany} onChange={(e) => setEditCompany(e.target.value)} />
                </div>
                <div className="form-group">
                  <label className="form-label">Contract Value ({currentStore.currency})</label>
                  <input className="form-input" type="number" min="0" step="0.01" value={editContractVal} onChange={(e) => setEditContractVal(e.target.value)} />
                </div>
                <div className="form-group">
                  <label className="form-label">Office Address</label>
                  <input className="form-input" value={editOfficeAddr} onChange={(e) => setEditOfficeAddr(e.target.value)} />
                </div>
                <div className="form-group">
                  <label className="form-label">Site Address</label>
                  <input className="form-input" value={editSiteAddr} onChange={(e) => setEditSiteAddr(e.target.value)} />
                </div>
                <div className="form-group">
                  <label className="form-label">Start Date</label>
                  <input className="form-input" type="date" value={editStart} onChange={(e) => setEditStart(e.target.value)} />
                </div>
                <div className="form-group">
                  <label className="form-label">Target Deadline</label>
                  <input className="form-input" type="date" value={editDeadline} onChange={(e) => setEditDeadline(e.target.value)} />
                </div>
                <div className="form-group">
                  <label className="form-label">Retention %</label>
                  <input className="form-input" type="number" min="0" max="100" step="0.5" value={editRetention} onChange={(e) => setEditRetention(e.target.value)} />
                </div>
              </div>
              <div className="form-group">
                <label className="form-label">Client Terms &amp; Conditions (printed on BOQ)</label>
                <textarea className="form-input" rows={3} value={editTerms} onChange={(e) => setEditTerms(e.target.value)} placeholder="Payment schedule, warranty, validity days..." />
              </div>
              <div className="form-group">
                <label className="form-label">Internal Notes (never visible to client)</label>
                <textarea className="form-input" rows={2} value={editInternal} onChange={(e) => setEditInternal(e.target.value)} />
              </div>
              <div style={{ display: 'flex', gap: '8px', justifyContent: 'flex-end' }}>
                <button type="button" className="btn btn-secondary btn-sm" onClick={() => setShowEditPlan(false)}>Cancel</button>
                <button type="submit" className="btn btn-primary btn-sm">Save Changes</button>
              </div>
            </form>
          </div>
        )}

        {/* Handover -> 6-Month SLA Modal */}
        {showHandoverModal && (
          <div className="modal-overlay" role="dialog" aria-modal="true" style={{ zIndex: 1000 }}>
            <form className="modal-content" onSubmit={(e) => void handleHandoverSLA(e)} style={{ maxWidth: '460px', background: '#ffffff' }}>
              <div className="modal-header"><h3 style={{ margin: 0 }}>Project Handover → 6-Month SLA</h3></div>
              <p style={{ fontSize: '0.82rem', color: 'var(--text-muted)', marginTop: 0 }}>
                Marks <strong>{project.name}</strong> as <strong>SUPPORT</strong> and automatically creates a 6-month post-handover SLA contract with evenly spaced preventive maintenance visit slots in <strong>Services &amp; AMC</strong>.
              </p>
              <div className="form-grid">
                <div className="form-group">
                  <label className="form-label">Handover Date</label>
                  <input className="form-input" type="date" value={slaDate} onChange={(e) => setSlaDate(e.target.value)} required />
                </div>
                <div className="form-group">
                  <label className="form-label">Included PM Visits</label>
                  <input className="form-input" type="number" min="0" value={slaVisits} onChange={(e) => setSlaVisits(e.target.value)} />
                </div>
                <div className="form-group">
                  <label className="form-label">Response SLA (Hours)</label>
                  <input className="form-input" type="number" min="1" value={slaHours} onChange={(e) => setSlaHours(e.target.value)} />
                </div>
              </div>
              <div className="form-group">
                <label className="form-label">Handover Notes</label>
                <textarea className="form-input" rows={2} value={slaNotes} onChange={(e) => setSlaNotes(e.target.value)} placeholder="Warranty scope, excluded consumables..." />
              </div>
              <div style={{ display: 'flex', gap: '8px', justifyContent: 'flex-end' }}>
                <button type="button" className="btn btn-secondary btn-sm" onClick={() => setShowHandoverModal(false)}>Cancel</button>
                <button type="submit" className="btn btn-primary btn-sm">Confirm Handover &amp; Start SLA</button>
              </div>
            </form>
          </div>
        )}
      </div>
    );
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: '10px' }}>
        <div>
          <h1 style={{ margin: 0, fontSize: '1.25rem', fontWeight: 800, display: 'flex', alignItems: 'center', gap: '8px' }}>
            <Briefcase size={18} /> Projects &amp; Solutions
          </h1>
          <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginTop: '2px' }}>
            End-to-end BOQ, supplier matrix, POs, DC challans, site logs, reversible expenses &amp; 6-month SLA handover.
          </div>
        </div>
        <button className="btn btn-primary" onClick={() => setShowCreate(true)}>
          <Plus size={14} /> New Project
        </button>
      </div>

      {/* Portfolio KPI Cards */}
      <div className="stats-grid" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(175px, 1fr))' }}>
        <div className="stat-card">
          <div>
            <div className="stat-label">Active Execution</div>
            <div className="stat-val">{listStats.active}</div>
            <div className="stat-sub">Survey → Testing</div>
          </div>
        </div>
        <div className="stat-card">
          <div>
            <div className="stat-label">Portfolio Value</div>
            <div className="stat-val">{formatMoney(currentStore.currency, listStats.contractSum)}</div>
            <div className="stat-sub">{projects.length} total projects</div>
          </div>
        </div>
        <div className="stat-card">
          <div>
            <div className="stat-label">Handed Over / SLA</div>
            <div className="stat-val">{listStats.support}</div>
            <div className="stat-sub">In post-handover support</div>
          </div>
        </div>
        <div className="stat-card">
          <div>
            <div className="stat-label">Overdue Deadlines</div>
            <div className="stat-val" style={listStats.overdue > 0 ? { color: '#b91c1c' } : undefined}>{listStats.overdue}</div>
            <div className="stat-sub">Require follow-up</div>
          </div>
        </div>
      </div>

      {error && <div className="notice notice-error" role="alert">{error}</div>}

      {/* Search & Filters */}
      <div className="card" style={{ padding: '12px 14px' }}>
        <div style={{ display: 'flex', gap: '10px', flexWrap: 'wrap', alignItems: 'center', marginBottom: '10px' }}>
          <div style={{ position: 'relative', flex: '1 1 240px' }}>
            <Search size={14} style={{ position: 'absolute', left: '10px', top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)' }} />
            <input
              className="form-input"
              style={{ width: '100%', paddingLeft: '30px' }}
              placeholder="Search by PRJ #, name, client, or site address..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
            />
          </div>
          <select className="form-select" style={{ width: '170px' }} value={typeFilter} onChange={(e) => setTypeFilter(e.target.value)}>
            <option value="ALL">All Types</option>
            {PROJECT_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
          </select>
        </div>
        <div style={{ display: 'flex', gap: '6px', flexWrap: 'wrap' }}>
          {['ALL', ...PROJECT_STATUSES].map((st) => (
            <button
              key={st}
              type="button"
              className={`btn btn-sm ${statusFilter === st ? 'btn-primary' : 'btn-secondary'}`}
              onClick={() => setStatusFilter(st)}
            >
              {st}
            </button>
          ))}
        </div>
      </div>

      {/* Create Project Modal */}
      {showCreate && (
        <div className="modal-overlay" role="dialog" aria-modal="true" style={{ zIndex: 1000 }}>
          <form className="modal-content" onSubmit={(e) => void handleCreate(e)} style={{ maxWidth: '520px', background: '#ffffff' }}>
            <div className="modal-header"><h3 style={{ margin: 0 }}>Create New Project</h3></div>
            <div className="form-grid">
              <div className="form-group">
                <label className="form-label">Project Name</label>
                <input className="form-input" placeholder="e.g. Dhaka HQ CCTV & Network" value={newName} onChange={(e) => setNewName(e.target.value)} required />
              </div>
              <div className="form-group">
                <label className="form-label">Solution Type</label>
                <select className="form-select" value={newType} onChange={(e) => setNewType(e.target.value as ProjectType)}>
                  {PROJECT_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
                </select>
              </div>
              <div className="form-group">
                <label className="form-label">Client / Company</label>
                <input className="form-input" value={newCompany} onChange={(e) => setNewCompany(e.target.value)} />
              </div>
              <div className="form-group">
                <label className="form-label">Site Address</label>
                <input className="form-input" value={newAddress} onChange={(e) => setNewAddress(e.target.value)} />
              </div>
              <div className="form-group">
                <label className="form-label">Contract Value ({currentStore.currency})</label>
                <input className="form-input" type="number" min="0" step="0.01" value={newContractValue} onChange={(e) => setNewContractValue(e.target.value)} />
              </div>
              <div className="form-group">
                <label className="form-label">Retention %</label>
                <input className="form-input" type="number" min="0" max="100" step="0.5" value={newRetention} onChange={(e) => setNewRetention(e.target.value)} />
              </div>
              <div className="form-group">
                <label className="form-label">Target Deadline</label>
                <input className="form-input" type="date" value={newDeadline} onChange={(e) => setNewDeadline(e.target.value)} />
              </div>
            </div>
            <div style={{ display: 'flex', gap: '8px', justifyContent: 'flex-end' }}>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => setShowCreate(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary btn-sm">Create Project</button>
            </div>
          </form>
        </div>
      )}

      {/* Projects Table */}
      <div className="card">
        <div className="table-container">
          <table className="data-table">
            <thead>
              <tr>
                <th>Project #</th>
                <th>Name &amp; Client</th>
                <th>Type</th>
                <th>Status</th>
                <th>Contract Value</th>
                <th>Deadline</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              {loading && <tr><td colSpan={7} className="notice-empty">Loading projects...</td></tr>}
              {!loading && filteredProjects.map((p) => {
                const overdue = isDeadlineOverdue(p.deadline, p.status);
                return (
                  <tr key={p.id}>
                    <td className="mono">{p.project_number}</td>
                    <td>
                      <div style={{ fontWeight: 700 }}>{p.name}</div>
                      <div style={{ fontSize: '0.73rem', color: 'var(--text-muted)' }}>{p.company_name || p.site_address || '—'}</div>
                    </td>
                    <td><span className="badge badge-outline">{p.project_type}</span></td>
                    <td><span className={p.status === 'SUPPORT' || p.status === 'HANDOVER' ? 'badge badge-active' : 'badge badge-pending'}>{p.status}</span></td>
                    <td style={{ fontWeight: 600 }}>{formatMoney(currentStore.currency, p.contract_value)}</td>
                    <td style={overdue ? { color: '#b91c1c', fontWeight: 700 } : undefined}>
                      {p.deadline || '—'}{overdue ? ' (Overdue)' : ''}
                    </td>
                    <td>
                      <button className="btn btn-secondary btn-sm" onClick={() => { setSelectedId(p.id); setDetailTab('overview'); }}>
                        Open
                      </button>
                    </td>
                  </tr>
                );
              })}
              {!loading && filteredProjects.length === 0 && (
                <tr><td colSpan={7} className="notice-empty">No matching projects found.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
