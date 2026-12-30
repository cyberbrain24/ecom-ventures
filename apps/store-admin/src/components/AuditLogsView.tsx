import React, { useCallback, useEffect, useState } from 'react';
import { ShieldAlert, RefreshCw, Download, Eye, Copy, Check, X } from 'lucide-react';
import {
  StoreAuditKPIs,
  StoreAuditLogEntry,
  downloadStoreAuditExport,
  fetchStoreAuditLogs,
  fetchStoreAuditModules,
} from '../lib/audit-api';
import { describeError } from '../lib/format';

interface AuditLogsViewProps {
  userRole: string;
}

export const AuditLogsView: React.FC<AuditLogsViewProps> = ({ userRole }) => {
  const isOwnerOrSuper = ['SUPER_ADMIN', 'STORE_OWNER'].includes(userRole.toUpperCase());

  const [entries, setEntries] = useState<StoreAuditLogEntry[]>([]);
  const [kpis, setKpis] = useState<StoreAuditKPIs>({
    total_deletes: 0,
    deletes_today: 0,
    unique_users: 0,
    unique_modules: 0,
  });
  const [modules, setModules] = useState<string[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(25);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [action, setAction] = useState('DELETE');
  const [moduleName, setModuleName] = useState('');
  const [search, setSearch] = useState('');
  const [dateFrom, setDateFrom] = useState('');
  const [dateTo, setDateTo] = useState('');

  const [drawerEntry, setDrawerEntry] = useState<StoreAuditLogEntry | null>(null);
  const [copied, setCopied] = useState(false);

  const loadLogs = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetchStoreAuditLogs({
        action,
        module_name: moduleName,
        search: search.trim(),
        date_from: dateFrom,
        date_to: dateTo,
        page,
        limit,
      });
      setEntries(Array.isArray(res.items) ? res.items : []);
      if (res.kpis) setKpis(res.kpis);
      setTotal(res.total || 0);
    } catch (err) {
      setError(describeError(err));
    } finally {
      setLoading(false);
    }
  }, [action, moduleName, search, dateFrom, dateTo, page, limit]);

  useEffect(() => {
    void loadLogs();
  }, [loadLogs]);

  useEffect(() => {
    void fetchStoreAuditModules()
      .then((list) => setModules(Array.isArray(list) ? list : []))
      .catch(() => setModules([]));
  }, []);

  const handleExport = async (format: 'jsonl' | 'csv' | 'json') => {
    setError(null);
    try {
      await downloadStoreAuditExport(format, action, moduleName);
    } catch (err) {
      setError(describeError(err));
    }
  };

  const totalPages = Math.max(1, Math.ceil(total / limit));

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: '10px' }}>
        <div>
          <h1 style={{ margin: 0, fontSize: '1.25rem', fontWeight: 800, display: 'flex', alignItems: 'center', gap: '8px' }}>
            <ShieldAlert size={18} /> Deletion &amp; Audit Logs
          </h1>
          <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginTop: '2px' }}>
            Immutable trail of deleted and modified records across all store modules (sensitive keys auto-redacted).
          </div>
        </div>
        <div style={{ display: 'flex', gap: '6px', flexWrap: 'wrap' }}>
          <button type="button" className="btn btn-secondary btn-sm" onClick={() => void loadLogs()}>
            <RefreshCw size={13} /> Refresh
          </button>
          {isOwnerOrSuper && (
            <>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => void handleExport('jsonl')}>
                <Download size={13} /> .log
              </button>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => void handleExport('csv')}>
                <Download size={13} /> .csv
              </button>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => void handleExport('json')}>
                <Download size={13} /> .json
              </button>
            </>
          )}
        </div>
      </div>

      {/* KPI Row */}
      <div className="stats-grid" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(170px, 1fr))' }}>
        <div className="stat-card"><div><div className="stat-label">Total Deletions</div><div className="stat-val">{kpis.total_deletes}</div></div></div>
        <div className="stat-card"><div><div className="stat-label">Deleted Today</div><div className="stat-val">{kpis.deletes_today}</div></div></div>
        <div className="stat-card"><div><div className="stat-label">Staff Actors</div><div className="stat-val">{kpis.unique_users}</div></div></div>
        <div className="stat-card"><div><div className="stat-label">Modules Affected</div><div className="stat-val">{kpis.unique_modules}</div></div></div>
      </div>

      {error && <div className="notice notice-error" role="alert">{error}</div>}

      {/* Filter Bar */}
      <div className="card" style={{ padding: '12px 14px' }}>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '8px', alignItems: 'end' }}>
          <div className="form-group" style={{ margin: 0, gridColumn: 'span 2' }}>
            <label className="form-label">Search</label>
            <input
              className="form-input"
              placeholder="Record ID, user email, module, or snapshot..."
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">Action</label>
            <select className="form-select" value={action} onChange={(e) => { setAction(e.target.value); setPage(1); }}>
              <option value="DELETE">Deletions Only</option>
              <option value="UPDATE">Updates Only</option>
              <option value="CREATE">Creates Only</option>
              <option value="ALL">All Actions</option>
            </select>
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">Module</label>
            <select className="form-select" value={moduleName} onChange={(e) => { setModuleName(e.target.value); setPage(1); }}>
              <option value="">All Modules</option>
              {modules.map((m) => <option key={m} value={m}>{m}</option>)}
            </select>
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">From Date</label>
            <input className="form-input" type="date" value={dateFrom} onChange={(e) => { setDateFrom(e.target.value); setPage(1); }} />
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">To Date</label>
            <input className="form-input" type="date" value={dateTo} onChange={(e) => { setDateTo(e.target.value); setPage(1); }} />
          </div>
        </div>
      </div>

      {/* Table */}
      <div className="card">
        <div className="table-container">
          <table className="data-table">
            <thead>
              <tr>
                <th>Timestamp (Dhaka)</th>
                <th>Action</th>
                <th>Module / Record</th>
                <th>Acted By</th>
                <th>Request / IP</th>
                <th>Snapshot</th>
              </tr>
            </thead>
            <tbody>
              {loading && <tr><td colSpan={6} className="notice-empty">Loading audit logs...</td></tr>}
              {!loading && entries.map((e) => {
                const dt = new Date(e.created_at);
                const dateStr = dt.toLocaleDateString('en-GB', { timeZone: 'Asia/Dhaka', day: '2-digit', month: 'short', year: 'numeric' });
                const timeStr = dt.toLocaleTimeString('en-GB', { timeZone: 'Asia/Dhaka', hour12: true });
                return (
                  <tr key={e.id}>
                    <td style={{ whiteSpace: 'nowrap' }}>
                      <div style={{ fontWeight: 600, fontSize: '0.8rem' }}>{dateStr}</div>
                      <div className="mono" style={{ fontSize: '0.72rem', color: 'var(--text-muted)' }}>{timeStr}</div>
                    </td>
                    <td>
                      <span className={e.action === 'DELETE' ? 'badge badge-pending' : e.action === 'CREATE' ? 'badge badge-active' : 'badge badge-outline'}>
                        {e.action}
                      </span>
                    </td>
                    <td>
                      <span className="badge badge-outline">{e.module_name}</span>{' '}
                      {e.record_id && <span className="mono" style={{ fontSize: '0.74rem' }}>{e.record_id}</span>}
                      {e.record_label && <div style={{ fontSize: '0.74rem', color: 'var(--text-muted)' }}>{e.record_label}</div>}
                    </td>
                    <td>
                      <div style={{ fontWeight: 600, fontSize: '0.8rem' }}>{e.actor_email || 'System'}</div>
                      <div style={{ fontSize: '0.7rem', color: 'var(--text-muted)' }}>{e.actor_role}</div>
                    </td>
                    <td style={{ maxWidth: '240px' }}>
                      <div className="mono" style={{ fontSize: '0.72rem', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }} title={`${e.request_method} ${e.request_path}`}>
                        {e.request_method} {e.request_path}
                      </div>
                      <div style={{ fontSize: '0.7rem', color: 'var(--text-muted)' }}>IP: {e.ip_address || '—'}</div>
                    </td>
                    <td>
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => { setDrawerEntry(e); setCopied(false); }}>
                        <Eye size={12} /> View
                      </button>
                    </td>
                  </tr>
                );
              })}
              {!loading && entries.length === 0 && (
                <tr><td colSpan={6} className="notice-empty">No matching audit logs found.</td></tr>
              )}
            </tbody>
          </table>
        </div>

        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: '10px', flexWrap: 'wrap', gap: '8px', fontSize: '0.8rem' }}>
          <span style={{ color: 'var(--text-muted)' }}>Total: {total} entries · Page {page} of {totalPages}</span>
          <div style={{ display: 'flex', gap: '6px', alignItems: 'center' }}>
            <select className="form-select" style={{ width: '90px' }} value={limit} onChange={(e) => { setLimit(Number(e.target.value)); setPage(1); }}>
              <option value={25}>25</option>
              <option value={50}>50</option>
              <option value={100}>100</option>
            </select>
            <button type="button" className="btn btn-secondary btn-sm" disabled={page <= 1} onClick={() => setPage((p) => Math.max(1, p - 1))}>Prev</button>
            <button type="button" className="btn btn-secondary btn-sm" disabled={page >= totalPages} onClick={() => setPage((p) => Math.min(totalPages, p + 1))}>Next</button>
          </div>
        </div>
      </div>

      {/* Slide-over Snapshot Drawer */}
      {drawerEntry && (
        <div
          className="modal-overlay"
          style={{ justifyContent: 'flex-end', alignItems: 'stretch', padding: 0, zIndex: 1000 }}
          onClick={() => setDrawerEntry(null)}
        >
          <div
            onClick={(e) => e.stopPropagation()}
            style={{
              width: 'min(520px, 100vw)',
              background: '#ffffff',
              height: '100%',
              overflowY: 'auto',
              padding: '18px',
              display: 'flex',
              flexDirection: 'column',
              gap: '14px',
              borderLeft: '1px solid var(--border)',
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h3 style={{ margin: 0, fontSize: '1.05rem', fontWeight: 800 }}>Audit Event Snapshot</h3>
              <div style={{ display: 'flex', gap: '6px' }}>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => {
                    void navigator.clipboard?.writeText(JSON.stringify(drawerEntry, null, 2));
                    setCopied(true);
                    setTimeout(() => setCopied(false), 1800);
                  }}
                >
                  {copied ? <Check size={12} /> : <Copy size={12} />} {copied ? 'Copied' : 'Copy JSON'}
                </button>
                <button type="button" className="btn btn-secondary btn-sm" onClick={() => setDrawerEntry(null)}>
                  <X size={13} />
                </button>
              </div>
            </div>

            <div className="card" style={{ padding: '12px' }}>
              <div className="stat-label" style={{ marginBottom: '6px' }}>Event Metadata</div>
              <table className="data-table" style={{ fontSize: '0.78rem' }}>
                <tbody>
                  <tr><td><strong>Log ID</strong></td><td className="mono">{drawerEntry.id}</td></tr>
                  <tr><td><strong>Timestamp</strong></td><td className="mono">{drawerEntry.created_at}</td></tr>
                  <tr><td><strong>Action</strong></td><td>{drawerEntry.action} ({drawerEntry.status_code})</td></tr>
                  <tr><td><strong>Module / Record</strong></td><td className="mono">{drawerEntry.module_name} / {drawerEntry.record_id || '—'}</td></tr>
                  <tr><td><strong>Actor</strong></td><td>{drawerEntry.actor_email || 'System'} ({drawerEntry.actor_role})</td></tr>
                  <tr><td><strong>Request</strong></td><td className="mono">{drawerEntry.request_method} {drawerEntry.request_path}</td></tr>
                  <tr><td><strong>Client IP</strong></td><td className="mono">{drawerEntry.ip_address || '—'}</td></tr>
                  <tr><td><strong>User Agent</strong></td><td style={{ wordBreak: 'break-word' }}>{drawerEntry.user_agent || '—'}</td></tr>
                </tbody>
              </table>
            </div>

            <div className="card" style={{ padding: '12px' }}>
              <div className="stat-label" style={{ marginBottom: '6px' }}>Redacted Payload Snapshot</div>
              <pre style={{ margin: 0, padding: '10px', background: '#f8fafc', borderRadius: '6px', fontSize: '0.74rem', overflowX: 'auto' }}>
                {JSON.stringify(drawerEntry.snapshot || {}, null, 2)}
              </pre>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
