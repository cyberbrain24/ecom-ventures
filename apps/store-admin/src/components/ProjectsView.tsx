import React, { useCallback, useEffect, useState } from 'react';
import { Briefcase, Plus, ArrowLeft, CheckCircle2, Sparkles } from 'lucide-react';
import { StoreBrand } from '../types/store';
import {
  Project,
  ProjectDetail,
  ProjectType,
  addProjectContact,
  addProjectItem,
  addSupplierQuote,
  chooseLowestQuotes,
  createProject,
  fetchProjectDetail,
  fetchProjects,
} from '../lib/projects-api';
import { describeError, formatMoney } from '../lib/format';
import { ProjectsM2Tabs } from './ProjectsM2Tabs';

type DetailTab = 'overview' | 'boq' | 'procurement' | 'field' | 'milestones' | 'portal';

interface ProjectsViewProps {
  currentStore: StoreBrand;
}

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

export const ProjectsView: React.FC<ProjectsViewProps> = ({ currentStore }) => {
  const [projects, setProjects] = useState<Project[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [detail, setDetail] = useState<ProjectDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showCreate, setShowCreate] = useState(false);
  const [detailTab, setDetailTab] = useState<DetailTab>('overview');

  const [newName, setNewName] = useState('');
  const [newType, setNewType] = useState<ProjectType>('IT_SOLUTIONS');
  const [newCompany, setNewCompany] = useState('');
  const [newAddress, setNewAddress] = useState('');

  const [contactName, setContactName] = useState('');
  const [contactPhone, setContactPhone] = useState('');

  const [itemDesc, setItemDesc] = useState('');
  const [itemQty, setItemQty] = useState('1');
  const [itemQuoted, setItemQuoted] = useState('0');
  const [itemCost, setItemCost] = useState('0');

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
      });
      setShowCreate(false);
      setNewName('');
      setNewCompany('');
      setNewAddress('');
      await loadList();
      setSelectedId(created.id);
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleAddContact = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId || !contactName.trim()) return;
    try {
      await addProjectContact(selectedId, { name: contactName.trim(), phone: contactPhone.trim() });
      setContactName('');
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
        line_type: 'MATERIAL',
        source: 'SUPPLIER',
        description: itemDesc.trim(),
        qty: Number(itemQty) || 1,
        quoted_unit_price: Number(itemQuoted) || 0,
        cost_unit_price: Number(itemCost) || 0,
      });
      setItemDesc('');
      setItemQty('1');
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
      await chooseLowestQuotes(selectedId);
      await loadDetail(selectedId);
    } catch (err) {
      setError(describeError(err));
    }
  };

  if (selectedId && detail) {
    const { project, workflow, money_bar, contacts, items, quotes } = detail;
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: '10px' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
            <button className="btn btn-secondary btn-sm" onClick={() => setSelectedId(null)}>
              <ArrowLeft size={14} /> Back
            </button>
            <div>
              <h1 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 800 }}>{project.name}</h1>
              <div style={{ fontSize: '0.76rem', color: 'var(--text-muted)', fontFamily: 'var(--font-mono)' }}>
                {project.project_number} · {project.project_type} · {project.status}
              </div>
            </div>
          </div>
        </div>

        {error && <div className="notice notice-error" role="alert">{error}</div>}

        <div style={{ display: 'flex', gap: '6px', flexWrap: 'wrap', borderBottom: '1px solid var(--border)', paddingBottom: '8px' }}>
          {(
            [
              ['overview', 'Overview'],
              ['boq', 'BOQ & Quotes'],
              ['procurement', 'POs & Challans'],
              ['field', 'Install & Expenses'],
              ['milestones', 'Milestones & Files'],
              ['portal', 'Client Portal'],
            ] as const
          ).map(([key, label]) => (
            <button
              key={key}
              type="button"
              className={`btn btn-sm ${detailTab === key ? 'btn-primary' : 'btn-secondary'}`}
              onClick={() => setDetailTab(key)}
            >
              {label}
            </button>
          ))}
        </div>

        {detailTab === 'overview' && (
          <>
            {/* 3-Number Money Bar */}
        <div className="stats-grid" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(170px, 1fr))' }}>
          <div className="stat-card">
            <div>
              <div className="stat-label">Quoted</div>
              <div className="stat-val">{formatMoney(currentStore.currency, money_bar.quoted)}</div>
            </div>
          </div>
          <div className="stat-card">
            <div>
              <div className="stat-label">Projected Profit</div>
              <div className="stat-val">{formatMoney(currentStore.currency, money_bar.projected_profit)}</div>
              <div className="stat-sub">{money_bar.projected_margin_pct.toFixed(1)}% margin</div>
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
            <div>
              <div className="stat-label">Cash Position</div>
              <div className="stat-val">{formatMoney(currentStore.currency, money_bar.cash_position)}</div>
              <div className="stat-sub">Collected: {formatMoney(currentStore.currency, money_bar.collected)}</div>
            </div>
          </div>
        </div>

        {/* 8-Step Guided Workflow Bar */}
        <div className="card">
          <div className="card-header">
            <div className="card-title">8-Step Project Workflow</div>
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))', gap: '8px' }}>
            {workflow.map((step) => (
              <div
                key={step.key}
                style={{
                  padding: '8px 10px',
                  borderRadius: '6px',
                  border: step.is_next ? '2px solid var(--primary)' : '1px solid var(--border)',
                  background: step.done ? 'var(--primary-light)' : '#ffffff',
                }}
              >
                <div style={{ fontSize: '0.68rem', fontWeight: 700, color: 'var(--text-muted)' }}>
                  Step {step.number} {step.is_next ? '· NEXT' : ''}
                </div>
                <div style={{ fontSize: '0.8rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '4px', marginTop: '2px' }}>
                  {step.done && <CheckCircle2 size={13} />}
                  <span>{step.label}</span>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Contacts */}
        <div className="card">
          <div className="card-header">
            <div className="card-title">Client Contacts ({contacts.length})</div>
          </div>
          <form onSubmit={(e) => void handleAddContact(e)} style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '10px' }}>
            <input className="form-input" placeholder="Contact name" value={contactName} onChange={(e) => setContactName(e.target.value)} />
            <input className="form-input" placeholder="Phone" value={contactPhone} onChange={(e) => setContactPhone(e.target.value)} />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Add Contact</button>
          </form>
            {contacts.length > 0 && (
              <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
                {contacts.map((c) => (
                  <div key={c.id} className="badge badge-outline">{c.name}{c.phone ? ` · ${c.phone}` : ''}</div>
                ))}
              </div>
            )}
          </div>
          </>
        )}

        {detailTab === 'boq' && (
          <>
            {/* BOQ Items */}
        <div className="card">
          <div className="card-header">
            <div className="card-title">BOQ &amp; Client Requirements ({items.length})</div>
          </div>
          <form onSubmit={(e) => void handleAddItem(e)} style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}>
            <input className="form-input" style={{ flex: '1 1 220px' }} placeholder="Item description" value={itemDesc} onChange={(e) => setItemDesc(e.target.value)} />
            <input className="form-input" style={{ width: '80px' }} type="number" min="1" placeholder="Qty" value={itemQty} onChange={(e) => setItemQty(e.target.value)} />
            <input className="form-input" style={{ width: '110px' }} type="number" min="0" placeholder="Quoted" value={itemQuoted} onChange={(e) => setItemQuoted(e.target.value)} />
            <input className="form-input" style={{ width: '110px' }} type="number" min="0" placeholder="Cost" value={itemCost} onChange={(e) => setItemCost(e.target.value)} />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Add Item</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Description</th>
                  <th>Qty</th>
                  <th>Quoted Unit</th>
                  <th>Cost Unit</th>
                  <th>Delivered</th>
                </tr>
              </thead>
              <tbody>
                {items.map((it) => (
                  <tr key={it.id}>
                    <td style={{ fontWeight: 600 }}>{it.description}</td>
                    <td>{it.qty} {it.unit}</td>
                    <td>{formatMoney(currentStore.currency, it.quoted_unit_price)}</td>
                    <td>{formatMoney(currentStore.currency, it.cost_unit_price ?? 0)}</td>
                    <td>{it.delivered_qty} / {it.qty}</td>
                  </tr>
                ))}
                {items.length === 0 && (
                  <tr><td colSpan={5} className="notice-empty">No BOQ items yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        {/* Supplier Price Comparison Matrix */}
        {quotes !== null && (
          <div className="card">
            <div className="card-header">
              <div className="card-title">Supplier Price Matrix ({quotes.length})</div>
              <button className="btn btn-secondary btn-sm" onClick={() => void handleChooseLowest()}>
                <Sparkles size={13} /> Choose Lowest for All
              </button>
            </div>
            <form onSubmit={(e) => void handleAddQuote(e)} style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}>
              <select className="form-select" value={quoteItemId} onChange={(e) => setQuoteItemId(e.target.value)}>
                <option value="">Select item...</option>
                {items.map((it) => <option key={it.id} value={it.id}>{it.description}</option>)}
              </select>
              <input className="form-input" placeholder="Supplier name" value={quoteSupplier} onChange={(e) => setQuoteSupplier(e.target.value)} />
              <input className="form-input" style={{ width: '110px' }} type="number" min="0" placeholder="Unit price" value={quotePrice} onChange={(e) => setQuotePrice(e.target.value)} />
              <input className="form-input" style={{ width: '90px' }} type="number" min="0" placeholder="Days" value={quoteLeadDays} onChange={(e) => setQuoteLeadDays(e.target.value)} />
              <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Add Quote</button>
            </form>
            <div className="table-container">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Supplier</th>
                    <th>Price</th>
                    <th>Lead Time</th>
                    <th>Status</th>
                  </tr>
                </thead>
                <tbody>
                  {quotes.map((q) => (
                    <tr key={q.id}>
                      <td style={{ fontWeight: 600 }}>{q.supplier_name}</td>
                      <td>{formatMoney(currentStore.currency, q.unit_price)}</td>
                      <td>{q.lead_time_days}d</td>
                      <td>{q.is_chosen ? <span className="badge badge-active">Chosen</span> : <span className="badge badge-outline">Offer</span>}</td>
                    </tr>
                  ))}
                  {quotes.length === 0 && (
                    <tr><td colSpan={4} className="notice-empty">No supplier quotes recorded yet.</td></tr>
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
      </div>
    );
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: '10px' }}>
        <div>
          <h1 style={{ margin: 0, fontSize: '1.25rem', fontWeight: 800, display: 'flex', alignItems: 'center', gap: '8px' }}>
            <Briefcase size={18} /> Projects &amp; BOQ
          </h1>
          <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginTop: '2px' }}>
            Manage IT Solutions, Interior, Electrical, CCTV, and Software projects with 8-step workflows.
          </div>
        </div>
        <button className="btn btn-primary" onClick={() => setShowCreate(!showCreate)}>
          <Plus size={14} /> New Project
        </button>
      </div>

      {error && <div className="notice notice-error" role="alert">{error}</div>}

      {showCreate && (
        <form className="card" onSubmit={(e) => void handleCreate(e)}>
          <div className="card-header"><div className="card-title">Create Project</div></div>
          <div className="form-grid">
            <div className="form-group">
              <label className="form-label">Project Name</label>
              <input className="form-input" value={newName} onChange={(e) => setNewName(e.target.value)} required />
            </div>
            <div className="form-group">
              <label className="form-label">Type</label>
              <select className="form-select" value={newType} onChange={(e) => setNewType(e.target.value as ProjectType)}>
                {PROJECT_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
              </select>
            </div>
            <div className="form-group">
              <label className="form-label">Company Name</label>
              <input className="form-input" value={newCompany} onChange={(e) => setNewCompany(e.target.value)} />
            </div>
            <div className="form-group">
              <label className="form-label">Site Address</label>
              <input className="form-input" value={newAddress} onChange={(e) => setNewAddress(e.target.value)} />
            </div>
          </div>
          <div style={{ display: 'flex', gap: '8px', justifyContent: 'flex-end' }}>
            <button type="button" className="btn btn-secondary btn-sm" onClick={() => setShowCreate(false)}>Cancel</button>
            <button type="submit" className="btn btn-primary btn-sm">Create</button>
          </div>
        </form>
      )}

      <div className="card">
        <div className="table-container">
          <table className="data-table">
            <thead>
              <tr>
                <th>Number</th>
                <th>Name</th>
                <th>Type</th>
                <th>Status</th>
                <th>Company</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              {loading && <tr><td colSpan={6} className="notice-empty">Loading projects...</td></tr>}
              {!loading && projects.map((p) => (
                <tr key={p.id}>
                  <td className="mono">{p.project_number}</td>
                  <td style={{ fontWeight: 700 }}>{p.name}</td>
                  <td><span className="badge badge-outline">{p.project_type}</span></td>
                  <td><span className="badge badge-pending">{p.status}</span></td>
                  <td>{p.company_name || '—'}</td>
                  <td>
                    <button className="btn btn-secondary btn-sm" onClick={() => setSelectedId(p.id)}>
                      Open
                    </button>
                  </td>
                </tr>
              ))}
              {!loading && projects.length === 0 && (
                <tr><td colSpan={6} className="notice-empty">No projects yet. Create your first project above.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
