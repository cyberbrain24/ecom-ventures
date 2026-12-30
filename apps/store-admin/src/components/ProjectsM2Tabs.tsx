import React, { useState } from 'react';
import { Plus, RotateCcw, CheckCircle2, Trash2, Lock, Send } from 'lucide-react';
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

  // Challan state
  const [dcDirection, setDcDirection] = useState<ChallanDirection>('DELIVERY');
  const [dcItemId, setDcItemId] = useState(items[0]?.id ?? '');
  const [dcQty, setDcQty] = useState('1');
  const [dcReceivedBy, setDcReceivedBy] = useState('');

  // Install log state
  const [logDate, setLogDate] = useState(new Date().toISOString().slice(0, 10));
  const [logHeadcount, setLogHeadcount] = useState('2');
  const [logProgress, setLogProgress] = useState('10');
  const [logWork, setLogWork] = useState('');
  const [logBlocker, setLogBlocker] = useState('');

  // Expense state
  const [expCategory, setExpCategory] = useState<ExpenseCategory>('CONVEYANCE');
  const [expAmount, setExpAmount] = useState('');
  const [expDesc, setExpDesc] = useState('');
  const [reverseTarget, setReverseTarget] = useState<{ id: string; label: string } | null>(null);
  const [reverseReason, setReverseReason] = useState('');

  // Milestone state
  const [msStage, setMsStage] = useState<MilestoneStage>('ADVANCE');
  const [msLabel, setMsLabel] = useState('');
  const [msDue, setMsDue] = useState('');
  const [payInputs, setPayInputs] = useState<Record<string, string>>({});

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
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
        <div className="card">
          <div className="card-header">
            <div className="card-title">Purchase Orders ({purchase_orders.length})</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!poSupplier.trim() || !poItemId) return;
              void runAction(async () => {
                await createPurchaseOrder(project.id, {
                  supplier_name: poSupplier.trim(),
                  items: [{ item_id: poItemId, qty: Number(poQty) || 1, unit_cost: Number(poUnitCost) || 0 }],
                });
                setPoSupplier('');
              });
            }}
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}
          >
            <input className="form-input" placeholder="Supplier name" value={poSupplier} onChange={(e) => setPoSupplier(e.target.value)} />
            <select className="form-select" value={poItemId} onChange={(e) => setPoItemId(e.target.value)}>
              <option value="">Select BOQ item...</option>
              {items.map((it) => <option key={it.id} value={it.id}>{it.description}</option>)}
            </select>
            <input className="form-input" style={{ width: '80px' }} type="number" min="0.01" step="0.01" value={poQty} onChange={(e) => setPoQty(e.target.value)} placeholder="Qty" />
            <input className="form-input" style={{ width: '110px' }} type="number" min="0" step="0.01" value={poUnitCost} onChange={(e) => setPoUnitCost(e.target.value)} placeholder="Unit cost" />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Issue PO</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>PO #</th><th>Supplier</th><th>Status</th><th>Total</th><th>Lines</th></tr>
              </thead>
              <tbody>
                {purchase_orders.map((po) => (
                  <tr key={po.id}>
                    <td className="mono">{po.po_number}</td>
                    <td style={{ fontWeight: 600 }}>{po.supplier_name}</td>
                    <td><span className="badge badge-outline">{po.status}</span></td>
                    <td>{formatMoney(currentStore.currency, po.total_amount)}</td>
                    <td>{po.items.map((li) => `${li.description || 'Item'} (${li.qty})`).join(', ')}</td>
                  </tr>
                ))}
                {purchase_orders.length === 0 && (
                  <tr><td colSpan={5} className="notice-empty">No purchase orders issued yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <div className="card-title">Delivery Challans ({challans.length})</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!dcItemId) return;
              void runAction(async () => {
                await createChallan(project.id, {
                  direction: dcDirection,
                  received_by: dcReceivedBy.trim(),
                  items: [{ item_id: dcItemId, qty: Number(dcQty) || 1 }],
                });
                setDcReceivedBy('');
              });
            }}
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}
          >
            <select className="form-select" value={dcDirection} onChange={(e) => setDcDirection(e.target.value as ChallanDirection)}>
              <option value="DELIVERY">DELIVERY</option>
              <option value="RETURN">RETURN</option>
              <option value="WASTAGE">WASTAGE</option>
            </select>
            <select className="form-select" value={dcItemId} onChange={(e) => setDcItemId(e.target.value)}>
              <option value="">Select BOQ item...</option>
              {items.map((it) => <option key={it.id} value={it.id}>{it.description} ({it.delivered_qty}/{it.qty})</option>)}
            </select>
            <input className="form-input" style={{ width: '80px' }} type="number" min="0.01" step="0.01" value={dcQty} onChange={(e) => setDcQty(e.target.value)} placeholder="Qty" />
            <input className="form-input" placeholder="Received by" value={dcReceivedBy} onChange={(e) => setDcReceivedBy(e.target.value)} />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Issue Challan</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Challan #</th><th>Direction</th><th>Date</th><th>Received By</th><th>Items</th></tr>
              </thead>
              <tbody>
                {challans.map((c) => (
                  <tr key={c.id}>
                    <td className="mono">{c.challan_number}</td>
                    <td><span className="badge badge-outline">{c.direction}</span></td>
                    <td>{c.challan_date}</td>
                    <td>{c.received_by || '—'}</td>
                    <td>{c.items.map((ci) => `${ci.description || 'Item'} (${ci.qty})`).join(', ')}</td>
                  </tr>
                ))}
                {challans.length === 0 && (
                  <tr><td colSpan={5} className="notice-empty">No delivery challans issued yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    );
  }

  if (activeTab === 'field') {
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
        <div className="card">
          <div className="card-header">
            <div className="card-title">Daily Installation Logs ({install_logs.length})</div>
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
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}
          >
            <input className="form-input" type="date" value={logDate} onChange={(e) => setLogDate(e.target.value)} />
            <input className="form-input" style={{ width: '90px' }} type="number" min="0" value={logHeadcount} onChange={(e) => setLogHeadcount(e.target.value)} placeholder="Staff" />
            <input className="form-input" style={{ width: '95px' }} type="number" min="0" max="100" value={logProgress} onChange={(e) => setLogProgress(e.target.value)} placeholder="Progress %" />
            <input className="form-input" style={{ flex: '1 1 200px' }} placeholder="Work done today" value={logWork} onChange={(e) => setLogWork(e.target.value)} />
            <input className="form-input" placeholder="Blocker note" value={logBlocker} onChange={(e) => setLogBlocker(e.target.value)} />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Save Log</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Date</th><th>Staff</th><th>Progress</th><th>Work Done</th><th>Blocker</th></tr>
              </thead>
              <tbody>
                {install_logs.map((l) => (
                  <tr key={l.id}>
                    <td className="mono">{l.log_date}</td>
                    <td>{l.headcount}</td>
                    <td style={{ fontWeight: 700 }}>{l.progress_pct}%</td>
                    <td>{l.work_done || '—'}</td>
                    <td>{l.blocker_note || '—'}</td>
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
            <div className="card-title">Site Expenses — Reversible Ledger ({expenses.length})</div>
          </div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!expAmount) return;
              void runAction(async () => {
                await createExpense(project.id, {
                  category: expCategory,
                  amount: Number(expAmount),
                  description: expDesc.trim(),
                });
                setExpAmount('');
                setExpDesc('');
              });
            }}
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}
          >
            <select className="form-select" value={expCategory} onChange={(e) => setExpCategory(e.target.value as ExpenseCategory)}>
              {EXPENSE_CATEGORIES.map((c) => <option key={c} value={c}>{c}</option>)}
            </select>
            <input className="form-input" style={{ width: '110px' }} type="number" min="0.01" step="0.01" placeholder="Amount" value={expAmount} onChange={(e) => setExpAmount(e.target.value)} />
            <input className="form-input" style={{ flex: '1 1 200px' }} placeholder="Description (conveyance, food, local buy...)" value={expDesc} onChange={(e) => setExpDesc(e.target.value)} />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Add Expense</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Date</th><th>Category</th><th>Amount</th><th>Description</th><th>Status</th><th>Actions</th></tr>
              </thead>
              <tbody>
                {expenses.map((ex) => (
                  <tr key={ex.id}>
                    <td className="mono">{ex.expense_date}</td>
                    <td>{ex.category}</td>
                    <td style={{ fontWeight: 600 }}>{formatMoney(currentStore.currency, ex.amount)}</td>
                    <td>{ex.description || '—'}{ex.reversed_reason ? ` (Reversed: ${ex.reversed_reason})` : ''}</td>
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
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
        <div className="card">
          <div className="card-header">
            <div className="card-title">Payment Milestones ({milestones.length})</div>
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
                });
                setMsLabel('');
                setMsDue('');
              });
            }}
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}
          >
            <select className="form-select" value={msStage} onChange={(e) => setMsStage(e.target.value as MilestoneStage)}>
              {MILESTONE_STAGES.map((s) => <option key={s} value={s}>{s}</option>)}
            </select>
            <input className="form-input" style={{ flex: '1 1 200px' }} placeholder="Label (e.g. 40% Advance)" value={msLabel} onChange={(e) => setMsLabel(e.target.value)} />
            <input className="form-input" style={{ width: '120px' }} type="number" min="0" step="0.01" placeholder="Due amount" value={msDue} onChange={(e) => setMsDue(e.target.value)} />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Add Milestone</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Stage</th><th>Label</th><th>Due</th><th>Paid</th><th>Status</th><th>Record Payment</th></tr>
              </thead>
              <tbody>
                {milestones.map((m) => (
                  <tr key={m.id}>
                    <td>{m.stage}</td>
                    <td style={{ fontWeight: 600 }}>{m.label}</td>
                    <td>{formatMoney(currentStore.currency, m.due_amount)}</td>
                    <td>{formatMoney(currentStore.currency, m.paid_amount)}</td>
                    <td><span className={m.status === 'PAID' ? 'badge badge-active' : 'badge badge-outline'}>{m.status}</span></td>
                    <td>
                      <div style={{ display: 'flex', gap: '6px' }}>
                        <input
                          className="form-input"
                          style={{ width: '90px' }}
                          type="number"
                          min="0.01"
                          step="0.01"
                          placeholder="Amount"
                          value={payInputs[m.id] ?? ''}
                          onChange={(e) => setPayInputs((prev) => ({ ...prev, [m.id]: e.target.value }))}
                        />
                        <button
                          type="button"
                          className="btn btn-secondary btn-sm"
                          onClick={() => {
                            const amt = Number(payInputs[m.id] ?? 0);
                            if (amt <= 0) return;
                            void runAction(async () => {
                              await recordMilestonePayment(project.id, m.id, { amount: amt });
                              setPayInputs((prev) => ({ ...prev, [m.id]: '' }));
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
                  <tr><td colSpan={6} className="notice-empty">No payment milestones yet.</td></tr>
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
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px', alignItems: 'center' }}
          >
            <select className="form-select" value={fileCategory} onChange={(e) => setFileCategory(e.target.value)}>
              <option value="SITE_PHOTO">SITE_PHOTO</option>
              <option value="DESIGN">DESIGN</option>
              <option value="PO">PO</option>
              <option value="SIGNED_DC">SIGNED_DC</option>
              <option value="CONTRACT">CONTRACT</option>
              <option value="OTHER">OTHER</option>
            </select>
            <input className="form-input" placeholder="Title" value={fileTitle} onChange={(e) => setFileTitle(e.target.value)} />
            <input className="form-input" style={{ flex: '1 1 200px' }} placeholder="R2 object key" value={fileKey} onChange={(e) => setFileKey(e.target.value)} />
            <label style={{ fontSize: '0.8rem', display: 'flex', alignItems: 'center', gap: '4px' }}>
              <input type="checkbox" checked={fileClientVisible} onChange={(e) => setFileClientVisible(e.target.checked)} />
              Client visible
            </label>
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Attach</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Category</th><th>Title</th><th>R2 Key</th><th>Visibility</th><th>Action</th></tr>
              </thead>
              <tbody>
                {files.map((f) => (
                  <tr key={f.id}>
                    <td>{f.category}</td>
                    <td style={{ fontWeight: 600 }}>{f.title}</td>
                    <td className="mono">{f.file_key}</td>
                    <td>{f.is_client_visible ? 'Client' : 'Internal'}</td>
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
        </div>
        <p style={{ fontSize: '0.82rem', color: 'var(--text-muted)', marginTop: 0 }}>
          Share project number <strong>{project.project_number}</strong> and a 6-digit PIN with the client. The portal locks after 5 wrong attempts and never exposes cost, margin, quotes, or internal notes.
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
          <label style={{ fontSize: '0.85rem', display: 'flex', alignItems: 'center', gap: '6px' }}>
            <input type="checkbox" checked={portalEnabled} onChange={(e) => setPortalEnabled(e.target.checked)} />
            Portal Enabled
          </label>
          <input
            className="form-input"
            style={{ width: '160px' }}
            placeholder="New 6-digit PIN"
            maxLength={6}
            value={portalPin}
            onChange={(e) => setPortalPin(e.target.value.replace(/\D/g, ''))}
          />
          <button type="submit" className="btn btn-primary btn-sm">Save Portal Settings</button>
        </form>
      </div>

      <div className="card">
        <div className="card-header">
          <div className="card-title">Portal Thread ({portal_messages.length})</div>
        </div>
        <div style={{ display: 'flex', flexDirection: 'column', gap: '8px', marginBottom: '12px' }}>
          {portal_messages.map((m) => (
            <div key={m.id} style={{ padding: '8px 10px', border: '1px solid var(--border)', borderRadius: '6px' }}>
              <div style={{ fontSize: '0.72rem', fontWeight: 700, color: 'var(--text-muted)' }}>
                {m.sender_type} · {m.sender_name || 'User'} · {m.message_type}
              </div>
              <div style={{ fontSize: '0.86rem', marginTop: '2px' }}>{m.body}</div>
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
