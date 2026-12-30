import React, { useState } from 'react';
import {
  Plus,
  RotateCcw,
  CheckCircle2,
  Trash2,
  Lock,
  Send,
  Printer,
  Copy,
  Check,
} from 'lucide-react';
import { StoreBrand } from '../types/store';
import {
  ChallanDirection,
  ExpenseCategory,
  MilestoneStage,
  ProjectDetail,
  addProjectFile,
  approveExpense,
  configureProjectPortal,
  createChallan,
  createExpense,
  createMilestone,
  createPurchaseOrder,
  deleteProjectFile,
  postStaffPortalMessage,
  recordMilestonePayment,
  reverseExpense,
  upsertInstallLog,
} from '../lib/projects-api';
import { printDeliveryChallan, printPurchaseOrder } from '../lib/projects-print';
import { describeError, formatMoney } from '../lib/format';
import { ConfirmDeleteModal } from './ConfirmDeleteModal';

interface ProjectsM2TabsProps {
  currentStore: StoreBrand;
  detail: ProjectDetail;
  activeTab: 'procurement' | 'field' | 'milestones' | 'portal';
  onRefresh: () => Promise<void>;
  onError: (msg: string | null) => void;
}

const EXPENSE_CATEGORIES: ExpenseCategory[] = [
  'CONVEYANCE',
  'FOOD',
  'ACCOMMODATION',
  'WAGES',
  'TOOLS',
  'LOCAL_BUY',
  'OTHER',
];

const MILESTONE_STAGES: MilestoneStage[] = ['ADVANCE', 'PROGRESS', 'HANDOVER', 'RETENTION'];

export const ProjectsM2Tabs: React.FC<ProjectsM2TabsProps> = ({
  currentStore,
  detail,
  activeTab,
  onRefresh,
  onError,
}) => {
  const { project, items, purchase_orders, challans, install_logs, expenses, milestones, files, portal_messages } = detail;

  // PO state
  const [poSupplier, setPoSupplier] = useState('');
  const [poItemId, setPoItemId] = useState(items[0]?.id ?? '');
  const [poQty, setPoQty] = useState('1');
  const [poUnitCost, setPoUnitCost] = useState('0');
  const [poExpected, setPoExpected] = useState('');

  // Challan state
  const [dcDirection, setDcDirection] = useState<ChallanDirection>('DELIVERY');
  const [dcItemId, setDcItemId] = useState(items[0]?.id ?? '');
  const [dcQty, setDcQty] = useState('1');
  const [dcReceivedBy, setDcReceivedBy] = useState('');
  const [dcVehicle, setDcVehicle] = useState('');

  // Install log state
  const [logDate, setLogDate] = useState(new Date().toISOString().slice(0, 10));
  const [logHeadcount, setLogHeadcount] = useState('2');
  const [logProgress, setLogProgress] = useState(() => {
    const maxPct = install_logs.reduce((m, l) => Math.max(m, l.progress_pct), 0);
    return String(maxPct);
  });
  const [logWork, setLogWork] = useState('');
  const [logBlocker, setLogBlocker] = useState('');

  // Expense state
  const [expCategory, setExpCategory] = useState<ExpenseCategory>('CONVEYANCE');
  const [expAmount, setExpAmount] = useState('');
  const [expDate, setExpDate] = useState(new Date().toISOString().slice(0, 10));
  const [expDesc, setExpDesc] = useState('');
  const [reverseTarget, setReverseTarget] = useState<{ id: string; label: string } | null>(null);
  const [reverseReason, setReverseReason] = useState('');

  // Milestone state
  const [msStage, setMsStage] = useState<MilestoneStage>('ADVANCE');
  const [msLabel, setMsLabel] = useState('');
  const [msDue, setMsDue] = useState('');
  const [msDueDate, setMsDueDate] = useState('');
  const [payInputs, setPayInputs] = useState<Record<string, string>>({});
  const [payRefs, setPayRefs] = useState<Record<string, string>>({});

  // File state
  const [fileTitle, setFileTitle] = useState('');
  const [fileKey, setFileKey] = useState('');
  const [fileCategory, setFileCategory] = useState('SITE_PHOTO');
  const [fileClientVisible, setFileClientVisible] = useState(false);
  const [deleteFileTarget, setDeleteFileTarget] = useState<{ id: string; title: string } | null>(null);

  // Portal state
  const [portalEnabled, setPortalEnabled] = useState(project.portal_enabled);
  const [portalPin, setPortalPin] = useState('');
  const [portalMsg, setPortalMsg] = useState('');
  const [copiedRef, setCopiedRef] = useState(false);

  const runAction = async (fn: () => Promise<void>) => {
    onError(null);
    try {
      await fn();
      await onRefresh();
    } catch (err) {
      onError(describeError(err));
    }
  };

  if (activeTab === 'procurement') {
    const totalPOValue = purchase_orders.reduce((s, po) => s + po.total_amount, 0);
    const totalQty = items.reduce((s, it) => s + it.qty, 0);
    const deliveredQty = items.reduce((s, it) => s + it.delivered_qty, 0);
    const deliveryPct = totalQty > 0 ? Math.min(100, (deliveredQty / totalQty) * 100) : 0;

    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
        <div className="stats-grid" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))' }}>
          <div className="stat-card">
            <div>
              <div className="stat-label">Purchase Orders</div>
              <div className="stat-val">{purchase_orders.length}</div>
              <div className="stat-sub">Total: {formatMoney(currentStore.currency, totalPOValue)}</div>
            </div>
          </div>
          <div className="stat-card">
            <div>
              <div className="stat-label">Delivery Challans</div>
              <div className="stat-val">{challans.length}</div>
              <div className="stat-sub">Sequential DC-1, DC-2…</div>
            </div>
          </div>
          <div className="stat-card">
            <div style={{ width: '100%' }}>
              <div className="stat-label">Site Delivery Progress</div>
              <div className="stat-val">{deliveryPct.toFixed(0)}%</div>
              <div style={{ height: '6px', background: '#e5e7eb', borderRadius: '999px', marginTop: '6px', overflow: 'hidden' }}>
                <div style={{ width: `${deliveryPct}%`, height: '100%', background: 'var(--primary)' }} />
              </div>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <div className="card-title">Issue Partial / Full Purchase Order</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!poSupplier.trim() || !poItemId) return;
              void runAction(async () => {
                await createPurchaseOrder(project.id, {
                  supplier_name: poSupplier.trim(),
                  expected_date: poExpected || undefined,
                  items: [{ item_id: poItemId, qty: Number(poQty) || 1, unit_cost: Number(poUnitCost) || 0 }],
                });
                setPoSupplier('');
              });
            }}
            style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
          >
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Supplier Name</label>
              <input className="form-input" placeholder="e.g. Global Brand" value={poSupplier} onChange={(e) => setPoSupplier(e.target.value)} required />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">BOQ Item</label>
              <select className="form-select" value={poItemId} onChange={(e) => setPoItemId(e.target.value)} required>
                <option value="">Select BOQ item...</option>
                {items.map((it) => <option key={it.id} value={it.id}>{it.description}</option>)}
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Qty</label>
              <input className="form-input" type="number" min="0.01" step="0.01" value={poQty} onChange={(e) => setPoQty(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Unit Cost</label>
              <input className="form-input" type="number" min="0" step="0.01" value={poUnitCost} onChange={(e) => setPoUnitCost(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Expected Date</label>
              <input className="form-input" type="date" value={poExpected} onChange={(e) => setPoExpected(e.target.value)} />
            </div>
            <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
              <Plus size={13} /> Issue PO
            </button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>PO #</th><th>Supplier</th><th>Status</th><th>Total</th><th>Items</th><th>Print</th></tr>
              </thead>
              <tbody>
                {purchase_orders.map((po) => (
                  <tr key={po.id}>
                    <td className="mono">{po.po_number}</td>
                    <td style={{ fontWeight: 700 }}>{po.supplier_name}</td>
                    <td><span className="badge badge-outline">{po.status}</span></td>
                    <td style={{ fontWeight: 600 }}>{formatMoney(currentStore.currency, po.total_amount)}</td>
                    <td style={{ fontSize: '0.8rem' }}>{po.items.map((li) => `${li.description || 'Item'} (${li.qty})`).join(', ')}</td>
                    <td>
                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={() => printPurchaseOrder(currentStore.name, currentStore.currency, project, po)}
                      >
                        <Printer size={12} /> PO
                      </button>
                    </td>
                  </tr>
                ))}
                {purchase_orders.length === 0 && (
                  <tr><td colSpan={6} className="notice-empty">No purchase orders issued yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <div className="card-title">Site Delivery Challans (DC-1, DC-2…)</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!dcItemId) return;
              void runAction(async () => {
                await createChallan(project.id, {
                  direction: dcDirection,
                  received_by: dcReceivedBy.trim(),
                  vehicle_info: dcVehicle.trim(),
                  items: [{ item_id: dcItemId, qty: Number(dcQty) || 1 }],
                });
                setDcReceivedBy('');
                setDcVehicle('');
              });
            }}
            style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
          >
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Movement</label>
              <select className="form-select" value={dcDirection} onChange={(e) => setDcDirection(e.target.value as ChallanDirection)}>
                <option value="DELIVERY">DELIVERY</option>
                <option value="RETURN">RETURN</option>
                <option value="WASTAGE">WASTAGE</option>
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">BOQ Item</label>
              <select className="form-select" value={dcItemId} onChange={(e) => setDcItemId(e.target.value)} required>
                <option value="">Select BOQ item...</option>
                {items.map((it) => <option key={it.id} value={it.id}>{it.description} ({it.delivered_qty}/{it.qty})</option>)}
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Qty</label>
              <input className="form-input" type="number" min="0.01" step="0.01" value={dcQty} onChange={(e) => setDcQty(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Received By</label>
              <input className="form-input" placeholder="Site engineer" value={dcReceivedBy} onChange={(e) => setDcReceivedBy(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Vehicle / Carrier</label>
              <input className="form-input" placeholder="Pickup / Courier" value={dcVehicle} onChange={(e) => setDcVehicle(e.target.value)} />
            </div>
            <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
              <Plus size={13} /> Issue Challan
            </button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Challan #</th><th>Direction</th><th>Date</th><th>Received By</th><th>Vehicle</th><th>Items</th><th>Print</th></tr>
              </thead>
              <tbody>
                {challans.map((c) => (
                  <tr key={c.id}>
                    <td className="mono" style={{ fontWeight: 700 }}>{c.challan_number}</td>
                    <td><span className={c.direction === 'DELIVERY' ? 'badge badge-active' : 'badge badge-pending'}>{c.direction}</span></td>
                    <td className="mono">{c.challan_date}</td>
                    <td>{c.received_by || '—'}</td>
                    <td>{c.vehicle_info || '—'}</td>
                    <td style={{ fontSize: '0.8rem' }}>{c.items.map((ci) => `${ci.description || 'Item'} (${ci.qty})`).join(', ')}</td>
                    <td>
                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={() => printDeliveryChallan(currentStore.name, project, c)}
                      >
                        <Printer size={12} /> DC
                      </button>
                    </td>
                  </tr>
                ))}
                {challans.length === 0 && (
                  <tr><td colSpan={7} className="notice-empty">No delivery challans issued yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    );
  }

  if (activeTab === 'field') {
    const activeTotal = expenses.filter((e) => e.status !== 'REVERSED').reduce((s, e) => s + e.amount, 0);
    const reversedTotal = expenses.filter((e) => e.status === 'REVERSED').reduce((s, e) => s + e.amount, 0);
    const maxProgress = install_logs.reduce((m, l) => Math.max(m, l.progress_pct), 0);

    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
        <div className="stats-grid" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))' }}>
          <div className="stat-card">
            <div style={{ width: '100%' }}>
              <div className="stat-label">Latest Site Progress</div>
              <div className="stat-val">{maxProgress}%</div>
              <div style={{ height: '6px', background: '#e5e7eb', borderRadius: '999px', marginTop: '6px', overflow: 'hidden' }}>
                <div style={{ width: `${maxProgress}%`, height: '100%', background: 'var(--primary)' }} />
              </div>
            </div>
          </div>
          <div className="stat-card">
            <div>
              <div className="stat-label">Active Site Expenses</div>
              <div className="stat-val">{formatMoney(currentStore.currency, activeTotal)}</div>
              <div className="stat-sub">Conveyance, food, wages, local buy</div>
            </div>
          </div>
          <div className="stat-card">
            <div>
              <div className="stat-label">Reversed (Audited)</div>
              <div className="stat-val">{formatMoney(currentStore.currency, reversedTotal)}</div>
              <div className="stat-sub">Excluded from profit math</div>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <div className="card-title">Daily Installation Progress Logs</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void runAction(async () => {
                await upsertInstallLog(project.id, {
                  log_date: logDate,
                  headcount: Number(logHeadcount) || 0,
                  progress_pct: Number(logProgress) || 0,
                  work_done: logWork.trim(),
                  blocker_note: logBlocker.trim(),
                });
                setLogWork('');
                setLogBlocker('');
              });
            }}
            style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
          >
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Log Date</label>
              <input className="form-input" type="date" value={logDate} onChange={(e) => setLogDate(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Staff Headcount</label>
              <input className="form-input" type="number" min="0" value={logHeadcount} onChange={(e) => setLogHeadcount(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Progress %</label>
              <input className="form-input" type="number" min="0" max="100" value={logProgress} onChange={(e) => setLogProgress(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Work Done Today</label>
              <input className="form-input" placeholder="e.g. Cable pulling floor 3" value={logWork} onChange={(e) => setLogWork(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Blocker / Site Issue</label>
              <input className="form-input" placeholder="Optional" value={logBlocker} onChange={(e) => setLogBlocker(e.target.value)} />
            </div>
            <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
              <Plus size={13} /> Save Log
            </button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Date</th><th>Headcount</th><th>Progress</th><th>Work Done</th><th>Blocker</th></tr>
              </thead>
              <tbody>
                {install_logs.map((l) => (
                  <tr key={l.id}>
                    <td className="mono">{l.log_date}</td>
                    <td>{l.headcount} staff</td>
                    <td style={{ fontWeight: 700, width: '130px' }}>
                      <div>{l.progress_pct}%</div>
                      <div style={{ height: '4px', background: '#e5e7eb', borderRadius: '999px', marginTop: '3px', overflow: 'hidden' }}>
                        <div style={{ width: `${l.progress_pct}%`, height: '100%', background: 'var(--primary)' }} />
                      </div>
                    </td>
                    <td>{l.work_done || '—'}</td>
                    <td style={{ color: l.blocker_note ? '#b45309' : 'var(--text-muted)' }}>{l.blocker_note || '—'}</td>
                  </tr>
                ))}
                {install_logs.length === 0 && (
                  <tr><td colSpan={5} className="notice-empty">No daily installation logs yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <div className="card-title">Site Expenses — Reversible Audit Ledger</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!expAmount) return;
              void runAction(async () => {
                await createExpense(project.id, {
                  category: expCategory,
                  amount: Number(expAmount),
                  expense_date: expDate || undefined,
                  description: expDesc.trim(),
                });
                setExpAmount('');
                setExpDesc('');
              });
            }}
            style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
          >
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Category</label>
              <select className="form-select" value={expCategory} onChange={(e) => setExpCategory(e.target.value as ExpenseCategory)}>
                {EXPENSE_CATEGORIES.map((c) => <option key={c} value={c}>{c}</option>)}
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Date</label>
              <input className="form-input" type="date" value={expDate} onChange={(e) => setExpDate(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Amount</label>
              <input className="form-input" type="number" min="0.01" step="0.01" placeholder="0.00" value={expAmount} onChange={(e) => setExpAmount(e.target.value)} required />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Description</label>
              <input className="form-input" placeholder="CNG, lunch, local screws..." value={expDesc} onChange={(e) => setExpDesc(e.target.value)} />
            </div>
            <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
              <Plus size={13} /> Add Expense
            </button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Date</th><th>Category</th><th>Amount</th><th>Description</th><th>Status</th><th>Actions</th></tr>
              </thead>
              <tbody>
                {expenses.map((ex) => (
                  <tr key={ex.id} style={ex.status === 'REVERSED' ? { opacity: 0.65 } : undefined}>
                    <td className="mono">{ex.expense_date}</td>
                    <td><span className="badge badge-outline">{ex.category}</span></td>
                    <td style={{ fontWeight: 700, textDecoration: ex.status === 'REVERSED' ? 'line-through' : 'none' }}>
                      {formatMoney(currentStore.currency, ex.amount)}
                    </td>
                    <td>
                      {ex.description || '—'}
                      {ex.reversed_reason && <div style={{ fontSize: '0.72rem', color: '#b45309' }}>Reversed: {ex.reversed_reason}</div>}
                    </td>
                    <td><span className={ex.status === 'REVERSED' ? 'badge badge-pending' : ex.status === 'APPROVED' ? 'badge badge-active' : 'badge badge-outline'}>{ex.status}</span></td>
                    <td style={{ display: 'flex', gap: '6px' }}>
                      {ex.status !== 'APPROVED' && ex.status !== 'REVERSED' && (
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => void runAction(() => approveExpense(project.id, ex.id).then(() => undefined))}>
                          <CheckCircle2 size={12} /> Approve
                        </button>
                      )}
                      {ex.status !== 'REVERSED' && (
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => { setReverseTarget({ id: ex.id, label: `${ex.category} (${formatMoney(currentStore.currency, ex.amount)})` }); setReverseReason(''); }}>
                          <RotateCcw size={12} /> Reverse
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
                {expenses.length === 0 && (
                  <tr><td colSpan={6} className="notice-empty">No site expenses recorded yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        {reverseTarget && (
          <div className="modal-overlay" role="dialog" aria-modal="true" style={{ zIndex: 1000 }}>
            <div className="modal-content" style={{ maxWidth: '420px', background: '#ffffff' }}>
              <div className="modal-header">
                <h3 style={{ margin: 0 }}>Reverse Expense</h3>
              </div>
              <p style={{ fontSize: '0.85rem', margin: '0 0 10px' }}>
                Expenses are never deleted. Reversing <strong>{reverseTarget.label}</strong> excludes it from project totals while preserving the audit trail.
              </p>
              <input
                className="form-input"
                style={{ width: '100%', marginBottom: '12px' }}
                placeholder="Mandatory reversal reason"
                value={reverseReason}
                onChange={(e) => setReverseReason(e.target.value)}
              />
              <div style={{ display: 'flex', gap: '8px', justifyContent: 'flex-end' }}>
                <button type="button" className="btn btn-secondary btn-sm" onClick={() => setReverseTarget(null)}>Cancel</button>
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  disabled={!reverseReason.trim()}
                  onClick={() => {
                    const targetId = reverseTarget.id;
                    const reason = reverseReason.trim();
                    setReverseTarget(null);
                    void runAction(() => reverseExpense(project.id, targetId, reason).then(() => undefined));
                  }}
                >
                  Confirm Reversal
                </button>
              </div>
            </div>
          </div>
        )}
      </div>
    );
  }

  if (activeTab === 'milestones') {
    const totalDue = milestones.reduce((s, m) => s + m.due_amount, 0);
    const totalPaid = milestones.reduce((s, m) => s + m.paid_amount, 0);
    const collPct = totalDue > 0 ? Math.min(100, (totalPaid / totalDue) * 100) : 0;

    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
        <div className="stats-grid" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))' }}>
          <div className="stat-card">
            <div>
              <div className="stat-label">Scheduled Billing</div>
              <div className="stat-val">{formatMoney(currentStore.currency, totalDue)}</div>
            </div>
          </div>
          <div className="stat-card">
            <div>
              <div className="stat-label">Collected</div>
              <div className="stat-val">{formatMoney(currentStore.currency, totalPaid)}</div>
              <div className="stat-sub">Balance: {formatMoney(currentStore.currency, Math.max(0, totalDue - totalPaid))}</div>
            </div>
          </div>
          <div className="stat-card">
            <div style={{ width: '100%' }}>
              <div className="stat-label">Collection Progress</div>
              <div className="stat-val">{collPct.toFixed(0)}%</div>
              <div style={{ height: '6px', background: '#e5e7eb', borderRadius: '999px', marginTop: '6px', overflow: 'hidden' }}>
                <div style={{ width: `${collPct}%`, height: '100%', background: 'var(--primary)' }} />
              </div>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <div className="card-title">Payment Schedule &amp; Retention Milestones</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!msLabel.trim()) return;
              void runAction(async () => {
                await createMilestone(project.id, {
                  stage: msStage,
                  label: msLabel.trim(),
                  due_amount: Number(msDue) || 0,
                  due_date: msDueDate || undefined,
                });
                setMsLabel('');
                setMsDue('');
                setMsDueDate('');
              });
            }}
            style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(145px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
          >
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Stage</label>
              <select className="form-select" value={msStage} onChange={(e) => setMsStage(e.target.value as MilestoneStage)}>
                {MILESTONE_STAGES.map((s) => <option key={s} value={s}>{s}</option>)}
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Milestone Label</label>
              <input className="form-input" placeholder="e.g. 40% Work Order Advance" value={msLabel} onChange={(e) => setMsLabel(e.target.value)} required />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Due Amount</label>
              <input className="form-input" type="number" min="0" step="0.01" placeholder="0.00" value={msDue} onChange={(e) => setMsDue(e.target.value)} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Due Date</label>
              <input className="form-input" type="date" value={msDueDate} onChange={(e) => setMsDueDate(e.target.value)} />
            </div>
            <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
              <Plus size={13} /> Add Milestone
            </button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Stage</th><th>Label</th><th>Due</th><th>Paid</th><th>Invoice Ref</th><th>Status</th><th>Receive Payment</th></tr>
              </thead>
              <tbody>
                {milestones.map((m) => (
                  <tr key={m.id}>
                    <td><span className="badge badge-outline">{m.stage}</span></td>
                    <td style={{ fontWeight: 700 }}>
                      {m.label}
                      {m.due_date && <div style={{ fontSize: '0.72rem', color: 'var(--text-muted)' }}>Due {m.due_date}</div>}
                    </td>
                    <td>{formatMoney(currentStore.currency, m.due_amount)}</td>
                    <td style={{ fontWeight: 600 }}>{formatMoney(currentStore.currency, m.paid_amount)}</td>
                    <td className="mono">{m.invoice_ref || '—'}</td>
                    <td><span className={m.status === 'PAID' ? 'badge badge-active' : 'badge badge-outline'}>{m.status}</span></td>
                    <td>
                      <div style={{ display: 'flex', gap: '6px' }}>
                        <input
                          className="form-input"
                          style={{ width: '85px' }}
                          type="number"
                          min="0.01"
                          step="0.01"
                          placeholder="Amount"
                          value={payInputs[m.id] ?? ''}
                          onChange={(e) => setPayInputs((prev) => ({ ...prev, [m.id]: e.target.value }))}
                        />
                        <input
                          className="form-input"
                          style={{ width: '95px' }}
                          placeholder="Inv/Bank ref"
                          value={payRefs[m.id] ?? ''}
                          onChange={(e) => setPayRefs((prev) => ({ ...prev, [m.id]: e.target.value }))}
                        />
                        <button
                          type="button"
                          className="btn btn-secondary btn-sm"
                          onClick={() => {
                            const amt = Number(payInputs[m.id] ?? 0);
                            if (amt <= 0) return;
                            const ref = (payRefs[m.id] ?? '').trim();
                            void runAction(async () => {
                              await recordMilestonePayment(project.id, m.id, { amount: amt, invoice_ref: ref || undefined });
                              setPayInputs((prev) => ({ ...prev, [m.id]: '' }));
                              setPayRefs((prev) => ({ ...prev, [m.id]: '' }));
                            });
                          }}
                        >
                          Receive
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
                {milestones.length === 0 && (
                  <tr><td colSpan={7} className="notice-empty">No payment milestones yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <div className="card-title">Project Files &amp; R2 Attachments ({files.length})</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!fileTitle.trim() || !fileKey.trim()) return;
              void runAction(async () => {
                await addProjectFile(project.id, {
                  category: fileCategory,
                  title: fileTitle.trim(),
                  file_key: fileKey.trim(),
                  is_client_visible: fileClientVisible,
                });
                setFileTitle('');
                setFileKey('');
              });
            }}
            style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
          >
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Category</label>
              <select className="form-select" value={fileCategory} onChange={(e) => setFileCategory(e.target.value)}>
                <option value="SITE_PHOTO">SITE_PHOTO</option>
                <option value="DESIGN">DESIGN</option>
                <option value="PO">PO</option>
                <option value="SIGNED_DC">SIGNED_DC</option>
                <option value="CONTRACT">CONTRACT</option>
                <option value="OTHER">OTHER</option>
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">Title</label>
              <input className="form-input" placeholder="e.g. Floor 3 layout CAD" value={fileTitle} onChange={(e) => setFileTitle(e.target.value)} required />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">R2 Object Key</label>
              <input className="form-input" placeholder="stores/.../file.pdf" value={fileKey} onChange={(e) => setFileKey(e.target.value)} required />
            </div>
            <label style={{ fontSize: '0.8rem', display: 'flex', alignItems: 'center', gap: '6px', height: '36px' }}>
              <input type="checkbox" checked={fileClientVisible} onChange={(e) => setFileClientVisible(e.target.checked)} />
              Visible to client
            </label>
            <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
              <Plus size={13} /> Attach
            </button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Category</th><th>Title</th><th>R2 Key</th><th>Visibility</th><th>Action</th></tr>
              </thead>
              <tbody>
                {files.map((f) => (
                  <tr key={f.id}>
                    <td><span className="badge badge-outline">{f.category}</span></td>
                    <td style={{ fontWeight: 600 }}>{f.title}</td>
                    <td className="mono">{f.file_key}</td>
                    <td><span className={f.is_client_visible ? 'badge badge-active' : 'badge badge-outline'}>{f.is_client_visible ? 'Client' : 'Internal'}</span></td>
                    <td>
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => setDeleteFileTarget({ id: f.id, title: f.title })}>
                        <Trash2 size={12} /> Remove
                      </button>
                    </td>
                  </tr>
                ))}
                {files.length === 0 && (
                  <tr><td colSpan={5} className="notice-empty">No project files attached yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        <ConfirmDeleteModal
          isOpen={deleteFileTarget !== null}
          itemType="Project File"
          itemName={deleteFileTarget?.title ?? ''}
          warningMessage="Removes this R2 attachment metadata entry from the project."
          onClose={() => setDeleteFileTarget(null)}
          onConfirm={() => {
            if (!deleteFileTarget) return;
            const id = deleteFileTarget.id;
            setDeleteFileTarget(null);
            void runAction(() => deleteProjectFile(project.id, id));
          }}
        />
      </div>
    );
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
      <div className="card">
        <div className="card-header">
          <div className="card-title" style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
            <Lock size={15} /> No-Login Client Portal
          </div>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => {
              void navigator.clipboard?.writeText(project.project_number);
              setCopiedRef(true);
              setTimeout(() => setCopiedRef(false), 1800);
            }}
          >
            {copiedRef ? <Check size={12} /> : <Copy size={12} />} {project.project_number}
          </button>
        </div>
        <p style={{ fontSize: '0.82rem', color: 'var(--text-muted)', marginTop: 0 }}>
          Share project number <strong>{project.project_number}</strong> and a 6-digit PIN with your client. Automatically locks after 5 wrong PINs and never exposes internal costs, supplier quotes, profit margins, or private files.
        </p>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void runAction(async () => {
              await configureProjectPortal(project.id, {
                enabled: portalEnabled,
                pin: portalPin.trim() || undefined,
              });
              setPortalPin('');
            });
          }}
          style={{ display: 'flex', gap: '10px', flexWrap: 'wrap', alignItems: 'center' }}
        >
          <label style={{ fontSize: '0.85rem', fontWeight: 600, display: 'flex', alignItems: 'center', gap: '6px' }}>
            <input type="checkbox" checked={portalEnabled} onChange={(e) => setPortalEnabled(e.target.checked)} />
            Portal Enabled
          </label>
          <input
            className="form-input"
            style={{ width: '170px' }}
            placeholder="Set new 6-digit PIN"
            maxLength={6}
            value={portalPin}
            onChange={(e) => setPortalPin(e.target.value.replace(/\D/g, ''))}
          />
          <button type="submit" className="btn btn-primary btn-sm">Save Portal Settings</button>
        </form>
      </div>

      <div className="card">
        <div className="card-header">
          <div className="card-title">Client Communication Thread ({portal_messages.length})</div>
        </div>
        <div style={{ display: 'flex', flexDirection: 'column', gap: '8px', marginBottom: '12px' }}>
          {portal_messages.map((m) => (
            <div
              key={m.id}
              style={{
                padding: '10px 12px',
                border: '1px solid var(--border)',
                borderRadius: '6px',
                background: m.sender_type === 'STAFF' ? '#f8fafc' : '#ffffff',
              }}
            >
              <div style={{ fontSize: '0.72rem', fontWeight: 700, color: 'var(--text-muted)' }}>
                {m.sender_type} · {m.sender_name || 'User'} · {m.message_type}
              </div>
              <div style={{ fontSize: '0.86rem', marginTop: '3px' }}>{m.body}</div>
            </div>
          ))}
          {portal_messages.length === 0 && (
            <div className="notice-empty">No portal messages yet.</div>
          )}
        </div>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!portalMsg.trim()) return;
            void runAction(async () => {
              await postStaffPortalMessage(project.id, portalMsg.trim());
              setPortalMsg('');
            });
          }}
          style={{ display: 'flex', gap: '8px' }}
        >
          <input className="form-input" style={{ flex: 1 }} placeholder="Write a client-visible update..." value={portalMsg} onChange={(e) => setPortalMsg(e.target.value)} />
          <button type="submit" className="btn btn-primary btn-sm"><Send size={13} /> Send</button>
        </form>
      </div>
    </div>
  );
};
