import React, { useCallback, useEffect, useState } from 'react';
import { Wrench, Plus, CheckCircle2 } from 'lucide-react';
import { StoreBrand } from '../types/store';
import {
  AMCContract,
  ServiceType,
  SiteVisit,
  SupportTicket,
  TicketPriority,
  VisitType,
  completeVisit,
  createContract,
  createTicket,
  createVisit,
  fetchContracts,
  fetchTickets,
  fetchVisits,
  updateTicket,
} from '../lib/services-api';
import { describeError, formatMoney } from '../lib/format';

interface ServicesViewProps {
  currentStore: StoreBrand;
}

type ServicesTab = 'contracts' | 'visits' | 'tickets';

const SERVICE_TYPES: ServiceType[] = [
  'IT_SUPPORT',
  'CCTV',
  'NETWORK',
  'ELECTRICAL',
  'INTERIOR',
  'SOFTWARE',
  'MIXED',
];

const VISIT_TYPES: VisitType[] = ['PM_AMC', 'SLA_CALL', 'REPAIR', 'SURVEY', 'INSTALL', 'HANDOVER', 'INSPECTION'];

export const ServicesView: React.FC<ServicesViewProps> = ({ currentStore }) => {
  const [tab, setTab] = useState<ServicesTab>('contracts');
  const [contracts, setContracts] = useState<AMCContract[]>([]);
  const [visits, setVisits] = useState<SiteVisit[]>([]);
  const [tickets, setTickets] = useState<SupportTicket[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Contract form
  const [cCompany, setCCompany] = useState('');
  const [cType, setCType] = useState<ServiceType>('IT_SUPPORT');
  const [cValue, setCValue] = useState('0');
  const [cVisits, setCVisits] = useState('4');
  const [cStart, setCStart] = useState(new Date().toISOString().slice(0, 10));
  const [cEnd, setCEnd] = useState('');

  // Visit form
  const [vType, setVType] = useState<VisitType>('PM_AMC');
  const [vStaff, setVStaff] = useState('');
  const [vAddress, setVAddress] = useState('');
  const [vDate, setVDate] = useState(new Date().toISOString().slice(0, 10));
  const [completeModal, setCompleteModal] = useState<SiteVisit | null>(null);
  const [workDone, setWorkDone] = useState('');
  const [signedBy, setSignedBy] = useState('');

  // Ticket form
  const [tSubject, setTSubject] = useState('');
  const [tSerial, setTSerial] = useState('');
  const [tPriority, setTPriority] = useState<TicketPriority>('MEDIUM');
  const [tCustomer, setTCustomer] = useState('');

  const loadAll = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [c, v, t] = await Promise.all([fetchContracts(), fetchVisits(), fetchTickets()]);
      setContracts(Array.isArray(c) ? c : []);
      setVisits(Array.isArray(v) ? v : []);
      setTickets(Array.isArray(t) ? t : []);
    } catch (err) {
      setError(describeError(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  const runAction = async (fn: () => Promise<void>) => {
    setError(null);
    try {
      await fn();
      await loadAll();
    } catch (err) {
      setError(describeError(err));
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: '10px' }}>
        <div>
          <h1 style={{ margin: 0, fontSize: '1.25rem', fontWeight: 800, display: 'flex', alignItems: 'center', gap: '8px' }}>
            <Wrench size={18} /> Services, AMC/SLA &amp; Field Visits
          </h1>
          <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginTop: '2px' }}>
            Manage 6-month post-handover SLAs, paid AMCs, unified site visits, and serial-linked support tickets.
          </div>
        </div>
      </div>

      {error && <div className="notice notice-error" role="alert">{error}</div>}

      <div style={{ display: 'flex', gap: '6px', flexWrap: 'wrap', borderBottom: '1px solid var(--border)', paddingBottom: '8px' }}>
        <button type="button" className={`btn btn-sm ${tab === 'contracts' ? 'btn-primary' : 'btn-secondary'}`} onClick={() => setTab('contracts')}>
          AMC &amp; SLA Contracts ({contracts.length})
        </button>
        <button type="button" className={`btn btn-sm ${tab === 'visits' ? 'btn-primary' : 'btn-secondary'}`} onClick={() => setTab('visits')}>
          Site Visits ({visits.length})
        </button>
        <button type="button" className={`btn btn-sm ${tab === 'tickets' ? 'btn-primary' : 'btn-secondary'}`} onClick={() => setTab('tickets')}>
          Support Tickets ({tickets.length})
        </button>
      </div>

      {tab === 'contracts' && (
        <div className="card">
          <div className="card-header"><div className="card-title">Create AMC / SLA Contract</div></div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!cCompany.trim() || !cStart || !cEnd) return;
              void runAction(async () => {
                await createContract({
                  company_name: cCompany.trim(),
                  service_type: cType,
                  contract_value: Number(cValue) || 0,
                  included_visits: Number(cVisits) || 0,
                  start_date: cStart,
                  end_date: cEnd,
                });
                setCCompany('');
              });
            }}
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}
          >
            <input className="form-input" placeholder="Client / Company name" value={cCompany} onChange={(e) => setCCompany(e.target.value)} required />
            <select className="form-select" value={cType} onChange={(e) => setCType(e.target.value as ServiceType)}>
              {SERVICE_TYPES.map((s) => <option key={s} value={s}>{s}</option>)}
            </select>
            <input className="form-input" style={{ width: '110px' }} type="number" min="0" placeholder="Value" value={cValue} onChange={(e) => setCValue(e.target.value)} />
            <input className="form-input" style={{ width: '80px' }} type="number" min="0" placeholder="Visits" value={cVisits} onChange={(e) => setCVisits(e.target.value)} />
            <input className="form-input" type="date" value={cStart} onChange={(e) => setCStart(e.target.value)} required />
            <input className="form-input" type="date" value={cEnd} onChange={(e) => setCEnd(e.target.value)} required />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Add Contract</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>#</th><th>Company</th><th>Type</th><th>Window</th><th>Visits</th><th>Value</th><th>Status</th></tr>
              </thead>
              <tbody>
                {loading && <tr><td colSpan={7} className="notice-empty">Loading contracts...</td></tr>}
                {!loading && contracts.map((c) => (
                  <tr key={c.id}>
                    <td className="mono">{c.contract_number}</td>
                    <td style={{ fontWeight: 600 }}>{c.company_name}{c.is_warranty_sla ? ' (6m SLA)' : ''}</td>
                    <td>{c.service_type}</td>
                    <td className="mono">{c.start_date} → {c.end_date}</td>
                    <td>{c.included_visits}</td>
                    <td>{formatMoney(currentStore.currency, c.contract_value)}</td>
                    <td><span className={c.status === 'ACTIVE' ? 'badge badge-active' : 'badge badge-pending'}>{c.status}</span></td>
                  </tr>
                ))}
                {!loading && contracts.length === 0 && (
                  <tr><td colSpan={7} className="notice-empty">No AMC or SLA contracts yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {tab === 'visits' && (
        <div className="card">
          <div className="card-header"><div className="card-title">Schedule Unified Site Visit</div></div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!vDate) return;
              void runAction(async () => {
                await createVisit({
                  visit_type: vType,
                  assigned_staff_name: vStaff.trim(),
                  site_address: vAddress.trim(),
                  scheduled_date: vDate,
                });
                setVStaff('');
                setVAddress('');
              });
            }}
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}
          >
            <select className="form-select" value={vType} onChange={(e) => setVType(e.target.value as VisitType)}>
              {VISIT_TYPES.map((vt) => <option key={vt} value={vt}>{vt}</option>)}
            </select>
            <input className="form-input" placeholder="Assigned technician" value={vStaff} onChange={(e) => setVStaff(e.target.value)} />
            <input className="form-input" style={{ flex: '1 1 200px' }} placeholder="Site address" value={vAddress} onChange={(e) => setVAddress(e.target.value)} />
            <input className="form-input" type="date" value={vDate} onChange={(e) => setVDate(e.target.value)} required />
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Schedule Visit</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Visit #</th><th>Type</th><th>Date</th><th>Staff</th><th>Status</th><th>Action</th></tr>
              </thead>
              <tbody>
                {visits.map((v) => (
                  <tr key={v.id}>
                    <td className="mono">{v.visit_number}</td>
                    <td>{v.visit_type}</td>
                    <td className="mono">{v.scheduled_date}</td>
                    <td>{v.assigned_staff_name || '—'}</td>
                    <td><span className={v.status === 'COMPLETED' ? 'badge badge-active' : 'badge badge-outline'}>{v.status}</span></td>
                    <td>
                      {v.status !== 'COMPLETED' && (
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => { setCompleteModal(v); setWorkDone(''); setSignedBy(''); }}>
                          <CheckCircle2 size={12} /> Complete
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
                {visits.length === 0 && (
                  <tr><td colSpan={6} className="notice-empty">No site visits scheduled yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {tab === 'tickets' && (
        <div className="card">
          <div className="card-header"><div className="card-title">Open Support Ticket</div></div>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!tSubject.trim()) return;
              void runAction(async () => {
                await createTicket({
                  subject: tSubject.trim(),
                  serial_number: tSerial.trim(),
                  priority: tPriority,
                  customer_name: tCustomer.trim(),
                });
                setTSubject('');
                setTSerial('');
                setTCustomer('');
              });
            }}
            style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', marginBottom: '12px' }}
          >
            <input className="form-input" style={{ flex: '1 1 200px' }} placeholder="Issue subject" value={tSubject} onChange={(e) => setTSubject(e.target.value)} required />
            <input className="form-input" placeholder="Serial # (auto-links)" value={tSerial} onChange={(e) => setTSerial(e.target.value)} />
            <input className="form-input" placeholder="Customer name" value={tCustomer} onChange={(e) => setTCustomer(e.target.value)} />
            <select className="form-select" value={tPriority} onChange={(e) => setTPriority(e.target.value as TicketPriority)}>
              <option value="LOW">LOW</option>
              <option value="MEDIUM">MEDIUM</option>
              <option value="HIGH">HIGH</option>
              <option value="URGENT">URGENT</option>
            </select>
            <button type="submit" className="btn btn-primary btn-sm"><Plus size={13} /> Open Ticket</button>
          </form>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Ticket #</th><th>Subject</th><th>Serial</th><th>Priority</th><th>Status</th><th>Action</th></tr>
              </thead>
              <tbody>
                {tickets.map((t) => (
                  <tr key={t.id}>
                    <td className="mono">{t.ticket_number}</td>
                    <td style={{ fontWeight: 600 }}>{t.subject}</td>
                    <td className="mono">{t.serial_number || '—'}</td>
                    <td>{t.priority}</td>
                    <td><span className={t.status === 'RESOLVED' || t.status === 'CLOSED' ? 'badge badge-active' : 'badge badge-outline'}>{t.status}</span></td>
                    <td>
                      {t.status !== 'RESOLVED' && t.status !== 'CLOSED' && (
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => void runAction(() => updateTicket(t.id, { status: 'RESOLVED' }).then(() => undefined))}>
                          Resolve
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
                {tickets.length === 0 && (
                  <tr><td colSpan={6} className="notice-empty">No support tickets yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {completeModal && (
        <div className="modal-overlay" role="dialog" aria-modal="true" style={{ zIndex: 1000 }}>
          <div className="modal-content" style={{ maxWidth: '420px', background: '#ffffff' }}>
            <div className="modal-header"><h3 style={{ margin: 0 }}>Complete Visit {completeModal.visit_number}</h3></div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: '8px', marginBottom: '12px' }}>
              <input className="form-input" placeholder="Work done summary" value={workDone} onChange={(e) => setWorkDone(e.target.value)} />
              <input className="form-input" placeholder="Customer signed by" value={signedBy} onChange={(e) => setSignedBy(e.target.value)} />
            </div>
            <div style={{ display: 'flex', gap: '8px', justifyContent: 'flex-end' }}>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => setCompleteModal(null)}>Cancel</button>
              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() => {
                  const id = completeModal.id;
                  setCompleteModal(null);
                  void runAction(() => completeVisit(id, { work_done: workDone.trim(), customer_signed_by: signedBy.trim() }).then(() => undefined));
                }}
              >
                Confirm Complete
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
