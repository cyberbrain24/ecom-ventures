import React, { useCallback, useEffect, useState } from 'react';
import {
  Bot,
  CheckCircle2,
  Download,
  Inbox,
  MessageSquare,
  Plus,
  RefreshCw,
  Search,
  Send,
  Settings,
  Trash2,
  Upload,
  UserCheck,
  AlertCircle,
} from 'lucide-react';
import { ConfirmDeleteModal } from './ConfirmDeleteModal';
import {
  createLead,
  createSavedReply,
  deleteLead,
  deleteSavedReply,
  exportLeadsCSV,
  fetchLeadDetail,
  fetchLeadKPIs,
  fetchLeads,
  fetchLeadSettings,
  fetchSavedReplies,
  importLeadsCSV,
  LeadAutomationSettings,
  LeadChannel,
  LeadKPIs,
  LeadMessage,
  LeadRecord,
  LeadStatus,
  markLeadRead,
  postLeadMessage,
  SavedReply,
  toggleLeadAI,
  updateLead,
  updateLeadSettings,
} from '../lib/leads-api';
import { describeError } from '../lib/format';
import { StoreBrand } from '../types/store';

interface LeadsInboxViewProps {
  currentStore: StoreBrand;
  userRole: string;
}

const STATUS_OPTIONS: LeadStatus[] = [
  'NEW',
  'CONTACTED',
  'INTERESTED',
  'SITE_VISIT',
  'QUOTATION_SENT',
  'NEGOTIATION',
  'WON',
  'LOST',
];

const CHANNEL_OPTIONS: LeadChannel[] = [
  'EMAIL',
  'WHATSAPP',
  'MESSENGER',
  'INSTAGRAM',
  'LINKEDIN_MANUAL',
  'INTERNAL_NOTE',
];

const STATUS_COLORS: Record<LeadStatus, string> = {
  NEW: '#0284c7',
  CONTACTED: '#4f46e5',
  INTERESTED: '#7c3aed',
  SITE_VISIT: '#d97706',
  QUOTATION_SENT: '#0d9488',
  NEGOTIATION: '#ea580c',
  WON: '#15803d',
  LOST: '#64748b',
};

export const LeadsInboxView: React.FC<LeadsInboxViewProps> = ({ currentStore, userRole }) => {
  const isAdmin = ['STORE_OWNER', 'STORE_ADMIN', 'SUPER_ADMIN'].includes(userRole.toUpperCase());
  const [subTab, setSubTab] = useState<'inbox' | 'replies' | 'settings'>('inbox');
  const [kpis, setKpis] = useState<LeadKPIs | null>(null);
  const [leads, setLeads] = useState<LeadRecord[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [activeLead, setActiveLead] = useState<LeadRecord | null>(null);
  const [messages, setMessages] = useState<LeadMessage[]>([]);
  const [savedReplies, setSavedReplies] = useState<SavedReply[]>([]);
  const [settings, setSettings] = useState<LeadAutomationSettings | null>(null);

  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [search, setSearch] = useState('');
  const [overdueOnly, setOverdueOnly] = useState(false);

  const [replyText, setReplyText] = useState('');
  const [replyChannel, setReplyChannel] = useState<LeadChannel>('EMAIL');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const [showAddModal, setShowAddModal] = useState(false);
  const [newContactName, setNewContactName] = useState('');
  const [newCompanyName, setNewCompanyName] = useState('');
  const [newPhone, setNewPhone] = useState('');
  const [newEmail, setNewEmail] = useState('');
  const [newArea, setNewArea] = useState('');
  const [newService, setNewService] = useState('');
  const [newNotes, setNewNotes] = useState('');

  const [deletingLead, setDeletingLead] = useState<LeadRecord | null>(null);
  const [deletingReply, setDeletingReply] = useState<SavedReply | null>(null);

  const [replyTitle, setReplyTitle] = useState('');
  const [replyShortcut, setReplyShortcut] = useState('');
  const [replyBody, setReplyBody] = useState('');

  const loadList = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [k, list, replies] = await Promise.all([
        fetchLeadKPIs(),
        fetchLeads({ status: statusFilter, search, overdue: overdueOnly }),
        fetchSavedReplies(),
      ]);
      setKpis(k);
      setLeads(list);
      setSavedReplies(replies);
    } catch (err) {
      setError(describeError(err));
    } finally {
      setLoading(false);
    }
  }, [statusFilter, search, overdueOnly]);

  const loadSettings = useCallback(async () => {
    try {
      const s = await fetchLeadSettings();
      setSettings(s);
    } catch (err) {
      setError(describeError(err));
    }
  }, []);

  const openLead = useCallback(async (id: string) => {
    setSelectedId(id);
    try {
      const detail = await fetchLeadDetail(id);
      setActiveLead(detail.lead);
      setMessages(detail.messages);
      if (detail.lead.unread_count > 0) {
        await markLeadRead(id);
        setLeads((prev) => prev.map((l) => (l.id === id ? { ...l, unread_count: 0 } : l)));
      }
    } catch (err) {
      setError(describeError(err));
    }
  }, []);

  useEffect(() => {
    void loadList();
    void loadSettings();
  }, [loadList, loadSettings]);

  const flash = (msg: string) => {
    setNotice(msg);
    setTimeout(() => setNotice(null), 3500);
  };

  const handleCreateLead = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newContactName.trim()) return;
    setError(null);
    try {
      const created = await createLead({
        contact_name: newContactName.trim(),
        company_name: newCompanyName.trim(),
        phone: newPhone.trim(),
        email: newEmail.trim(),
        area: newArea.trim(),
        service_needed: newService.trim(),
        notes: newNotes.trim(),
        source: 'MANUAL',
      });
      setShowAddModal(false);
      setNewContactName('');
      setNewCompanyName('');
      setNewPhone('');
      setNewEmail('');
      setNewArea('');
      setNewService('');
      setNewNotes('');
      flash(`Lead ${created.lead_code} created.`);
      await loadList();
      await openLead(created.id);
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleSendMessage = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeLead || !replyText.trim()) return;
    setError(null);
    try {
      const msg = await postLeadMessage(activeLead.id, {
        channel: replyChannel,
        direction: replyChannel === 'INTERNAL_NOTE' ? 'INTERNAL' : 'OUTBOUND',
        body: replyText.trim(),
      });
      setMessages((prev) => [...prev, msg]);
      setReplyText('');
      flash(replyChannel === 'INTERNAL_NOTE' ? 'Internal note saved.' : `Logged outbound ${replyChannel} message.`);
      await loadList();
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleToggleAI = async () => {
    if (!activeLead) return;
    setError(null);
    try {
      const updated = await toggleLeadAI(activeLead.id, !activeLead.ai_enabled);
      setActiveLead(updated);
      setLeads((prev) => prev.map((l) => (l.id === updated.id ? updated : l)));
      flash(updated.ai_enabled ? 'Chat returned to AI assistant.' : 'AI paused — you have taken over this chat.');
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleStatusChange = async (status: LeadStatus) => {
    if (!activeLead) return;
    setError(null);
    try {
      const updated = await updateLead(activeLead.id, { status });
      setActiveLead(updated);
      setLeads((prev) => prev.map((l) => (l.id === updated.id ? updated : l)));
      flash(`Status updated to ${status}.`);
      await loadList();
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleCSVImport = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    try {
      const text = await file.text();
      const res = await importLeadsCSV(text);
      flash(`Imported ${res.imported} lead(s), skipped ${res.skipped_duplicates} duplicate(s).`);
      await loadList();
    } catch (err) {
      setError(describeError(err));
    } finally {
      e.target.value = '';
    }
  };

  const handleSaveSettings = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!settings) return;
    setError(null);
    try {
      const updated = await updateLeadSettings(settings);
      setSettings(updated);
      flash('Automation settings saved.');
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleAddSavedReply = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!replyTitle.trim() || !replyBody.trim()) return;
    setError(null);
    try {
      await createSavedReply({ title: replyTitle.trim(), shortcut: replyShortcut.trim(), body: replyBody.trim() });
      setReplyTitle('');
      setReplyShortcut('');
      setReplyBody('');
      flash('Saved reply added.');
      await loadList();
    } catch (err) {
      setError(describeError(err));
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '12px' }}>
        <div>
          <h1 style={{ margin: 0, fontSize: '1.25rem', fontWeight: 800, display: 'flex', alignItems: 'center', gap: '8px' }}>
            <Inbox size={20} color="#0d9488" />
            Leads &amp; Unified Inbox
          </h1>
          <p style={{ margin: '2px 0 0', fontSize: '0.78rem', color: 'var(--text-muted)' }}>
            Universal lead pipeline, omnichannel chat history, and AI-to-human takeover for <b>{currentStore.name}</b>
          </p>
        </div>
        <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
          <label className="btn btn-secondary" style={{ cursor: 'pointer', display: 'inline-flex', alignItems: 'center', gap: '6px' }}>
            <Upload size={14} /> Import CSV
            <input type="file" accept=".csv" onChange={handleCSVImport} style={{ display: 'none' }} />
          </label>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => exportLeadsCSV().catch((err) => setError(describeError(err)))}
          >
            <Download size={14} /> Export CSV
          </button>
          <button type="button" className="btn btn-secondary" onClick={() => void loadList()}>
            <RefreshCw size={14} /> Refresh
          </button>
          <button type="button" className="btn btn-primary" onClick={() => setShowAddModal(true)}>
            <Plus size={14} /> New Lead
          </button>
        </div>
      </div>

      {/* Notices */}
      {error && (
        <div style={{ background: '#fef2f2', border: '1px solid #fecaca', color: '#991b1b', padding: '10px 14px', borderRadius: '8px', fontSize: '0.8rem', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span style={{ display: 'flex', alignItems: 'center', gap: '6px' }}><AlertCircle size={15} /> {error}</span>
          <button type="button" onClick={() => setError(null)} style={{ background: 'transparent', border: 'none', color: '#991b1b', fontWeight: 700, cursor: 'pointer' }}>Dismiss</button>
        </div>
      )}
      {notice && (
        <div style={{ background: '#ecfdf5', border: '1px solid #a7f3d0', color: '#065f46', padding: '10px 14px', borderRadius: '8px', fontSize: '0.8rem', display: 'flex', alignItems: 'center', gap: '6px' }}>
          <CheckCircle2 size={15} /> {notice}
        </div>
      )}

      {/* KPI Cards */}
      {kpis && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))', gap: '10px' }}>
          {[
            ['Total Leads', kpis.total_leads],
            ['New', kpis.new_leads],
            ['Unread Chats', kpis.unread_chats],
            ['Site Visits', kpis.site_visits],
            ['Quotations', kpis.quotations_sent],
            ['Overdue Follow-up', kpis.overdue_followups],
            ['Human Takeover', kpis.human_takeovers],
            ['Won Deals', kpis.won_count],
          ].map(([label, val]) => (
            <div key={String(label)} className="card" style={{ padding: '12px' }}>
              <div style={{ fontSize: '0.7rem', color: 'var(--text-muted)', fontWeight: 600 }}>{label}</div>
              <div style={{ fontSize: '1.25rem', fontWeight: 800, marginTop: '2px' }}>{val}</div>
            </div>
          ))}
        </div>
      )}

      {/* Sub-navigation */}
      <div style={{ display: 'flex', gap: '8px', borderBottom: '1px solid var(--border)', paddingBottom: '8px' }}>
        <button type="button" className={`btn ${subTab === 'inbox' ? 'btn-primary' : 'btn-secondary'}`} onClick={() => setSubTab('inbox')}>
          <MessageSquare size={14} /> Inbox &amp; Leads
        </button>
        <button type="button" className={`btn ${subTab === 'replies' ? 'btn-primary' : 'btn-secondary'}`} onClick={() => setSubTab('replies')}>
          Saved Replies ({savedReplies.length})
        </button>
        {isAdmin && (
          <button type="button" className={`btn ${subTab === 'settings' ? 'btn-primary' : 'btn-secondary'}`} onClick={() => setSubTab('settings')}>
            <Settings size={14} /> Automation Settings
          </button>
        )}
      </div>

      {/* Main Split Inbox View */}
      {subTab === 'inbox' && (
        <div style={{ display: 'grid', gridTemplateColumns: 'minmax(280px, 360px) 1fr', gap: '14px', minHeight: '520px' }}>
          {/* Left Lead List */}
          <div className="card" style={{ padding: '12px', display: 'flex', flexDirection: 'column', gap: '10px' }}>
            <div style={{ position: 'relative' }}>
              <Search size={14} style={{ position: 'absolute', left: '10px', top: '10px', color: '#94a3b8' }} />
              <input
                className="form-input"
                style={{ paddingLeft: '32px' }}
                placeholder="Search name, company, phone..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
            </div>
            <div style={{ display: 'flex', gap: '6px' }}>
              <select className="form-input" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
                <option value="ALL">All Statuses</option>
                {STATUS_OPTIONS.map((s) => <option key={s} value={s}>{s}</option>)}
              </select>
              <button
                type="button"
                className={`btn ${overdueOnly ? 'btn-primary' : 'btn-secondary'}`}
                onClick={() => setOverdueOnly((v) => !v)}
              >
                Overdue
              </button>
            </div>

            <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', overflowY: 'auto', maxHeight: '440px' }}>
              {loading && <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)', padding: '12px' }}>Loading leads...</div>}
              {!loading && leads.length === 0 && (
                <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)', padding: '20px', textAlign: 'center' }}>
                  No leads found. Share your Contact page or click <b>New Lead</b>.
                </div>
              )}
              {leads.map((lead) => (
                <button
                  key={lead.id}
                  type="button"
                  onClick={() => void openLead(lead.id)}
                  style={{
                    textAlign: 'left',
                    padding: '10px',
                    borderRadius: '8px',
                    border: selectedId === lead.id ? '1.5px solid #0d9488' : '1px solid var(--border)',
                    background: selectedId === lead.id ? '#f0fdfa' : '#fff',
                    cursor: 'pointer',
                  }}
                >
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '6px' }}>
                    <strong style={{ fontSize: '0.82rem' }}>{lead.contact_name}</strong>
                    {lead.unread_count > 0 && (
                      <span style={{ background: '#0d9488', color: '#fff', fontSize: '0.68rem', fontWeight: 700, padding: '1px 6px', borderRadius: '999px' }}>
                        {lead.unread_count}
                      </span>
                    )}
                  </div>
                  {lead.company_name && <div style={{ fontSize: '0.73rem', color: 'var(--text-muted)' }}>{lead.company_name}</div>}
                  <div style={{ fontSize: '0.72rem', color: '#475569', marginTop: '4px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {lead.last_message_preview || lead.service_needed || lead.phone || lead.email || 'No messages yet'}
                  </div>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: '6px', fontSize: '0.68rem' }}>
                    <span style={{ color: STATUS_COLORS[lead.status], fontWeight: 700 }}>{lead.status}</span>
                    <span style={{ color: lead.ai_enabled ? '#0d9488' : '#ea580c', fontWeight: 600 }}>
                      {lead.ai_enabled ? 'AI Active' : 'Human'}
                    </span>
                  </div>
                </button>
              ))}
            </div>
          </div>

          {/* Right Conversation Thread */}
          <div className="card" style={{ padding: '14px', display: 'flex', flexDirection: 'column', gap: '12px' }}>
            {!activeLead ? (
              <div style={{ margin: 'auto', textAlign: 'center', color: 'var(--text-muted)', fontSize: '0.85rem' }}>
                Select a lead on the left to view full chat history and respond.
              </div>
            ) : (
              <>
                {/* Thread Header */}
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', flexWrap: 'wrap', gap: '10px', borderBottom: '1px solid var(--border)', paddingBottom: '10px' }}>
                  <div>
                    <div style={{ fontWeight: 800, fontSize: '1rem' }}>
                      {activeLead.contact_name} <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)', fontWeight: 500 }}>({activeLead.lead_code})</span>
                    </div>
                    <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)', marginTop: '2px' }}>
                      {[activeLead.company_name, activeLead.phone, activeLead.email, activeLead.area, activeLead.service_needed].filter(Boolean).join(' • ')}
                    </div>
                    {activeLead.ai_handoff_reason && (
                      <div style={{ fontSize: '0.72rem', color: '#c2410c', marginTop: '4px', fontWeight: 600 }}>
                        Handoff reason: {activeLead.ai_handoff_reason}
                      </div>
                    )}
                  </div>
                  <div style={{ display: 'flex', gap: '6px', flexWrap: 'wrap', alignItems: 'center' }}>
                    <select
                      className="form-input"
                      style={{ width: 'auto', fontSize: '0.75rem' }}
                      value={activeLead.status}
                      onChange={(e) => void handleStatusChange(e.target.value as LeadStatus)}
                    >
                      {STATUS_OPTIONS.map((s) => <option key={s} value={s}>{s}</option>)}
                    </select>
                    <button
                      type="button"
                      className={`btn ${activeLead.ai_enabled ? 'btn-secondary' : 'btn-primary'}`}
                      onClick={() => void handleToggleAI()}
                    >
                      {activeLead.ai_enabled ? <><UserCheck size={14} /> Take Over</> : <><Bot size={14} /> Return to AI</>}
                    </button>
                    {isAdmin && (
                      <button
                        type="button"
                        className="btn btn-secondary"
                        style={{ color: '#dc2626' }}
                        onClick={() => setDeletingLead(activeLead)}
                        title="Delete lead"
                      >
                        <Trash2 size={14} />
                      </button>
                    )}
                  </div>
                </div>

                {/* Messages */}
                <div style={{ flex: 1, overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: '8px', maxHeight: '340px' }}>
                  {messages.length === 0 && (
                    <div style={{ color: 'var(--text-muted)', fontSize: '0.8rem', padding: '16px', textAlign: 'center' }}>
                      No messages recorded yet.
                    </div>
                  )}
                  {messages.map((m) => (
                    <div
                      key={m.id}
                      style={{
                        alignSelf: m.direction === 'INBOUND' ? 'flex-start' : m.direction === 'INTERNAL' ? 'center' : 'flex-end',
                        maxWidth: '80%',
                        padding: '8px 12px',
                        borderRadius: '10px',
                        fontSize: '0.82rem',
                        background:
                          m.direction === 'INTERNAL'
                            ? '#fef9c3'
                            : m.direction === 'INBOUND'
                              ? '#f1f5f9'
                              : '#ccfbf1',
                        border: m.direction === 'INTERNAL' ? '1px solid #fde047' : '1px solid transparent',
                      }}
                    >
                      <div style={{ fontSize: '0.68rem', color: '#475569', marginBottom: '2px', fontWeight: 700 }}>
                        {m.sender_name || m.sender_type} • {m.channel} • {new Date(m.created_at).toLocaleString()}
                      </div>
                      <div style={{ whiteSpace: 'pre-wrap' }}>{m.body}</div>
                    </div>
                  ))}
                </div>

                {/* Reply Composer */}
                <form onSubmit={handleSendMessage} style={{ borderTop: '1px solid var(--border)', paddingTop: '10px', display: 'flex', flexDirection: 'column', gap: '8px' }}>
                  <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap', alignItems: 'center' }}>
                    <select className="form-input" style={{ width: 'auto' }} value={replyChannel} onChange={(e) => setReplyChannel(e.target.value as LeadChannel)}>
                      {CHANNEL_OPTIONS.map((c) => <option key={c} value={c}>{c}</option>)}
                    </select>
                    {savedReplies.length > 0 && (
                      <select
                        className="form-input"
                        style={{ width: 'auto' }}
                        defaultValue=""
                        onChange={(e) => {
                          const found = savedReplies.find((sr) => sr.id === e.target.value);
                          if (found) setReplyText(found.body);
                          e.target.value = '';
                        }}
                      >
                        <option value="">Insert saved reply...</option>
                        {savedReplies.map((sr) => <option key={sr.id} value={sr.id}>{sr.title}</option>)}
                      </select>
                    )}
                  </div>
                  <div style={{ display: 'flex', gap: '8px' }}>
                    <textarea
                      className="form-input"
                      rows={2}
                      placeholder={replyChannel === 'INTERNAL_NOTE' ? 'Add private internal note...' : 'Write reply or log outbound message...'}
                      value={replyText}
                      onChange={(e) => setReplyText(e.target.value)}
                    />
                    <button type="submit" className="btn btn-primary" style={{ alignSelf: 'flex-end' }}>
                      <Send size={14} /> Send
                    </button>
                  </div>
                </form>
              </>
            )}
          </div>
        </div>
      )}

      {/* Saved Replies Tab */}
      {subTab === 'replies' && (
        <div className="card" style={{ padding: '16px', display: 'flex', flexDirection: 'column', gap: '14px' }}>
          <form onSubmit={handleAddSavedReply} style={{ display: 'grid', gridTemplateColumns: '1fr 180px', gap: '8px' }}>
            <input className="form-input" placeholder="Reply title (e.g. Site Visit Offer)" value={replyTitle} onChange={(e) => setReplyTitle(e.target.value)} required />
            <input className="form-input" placeholder="Shortcut (e.g. /visit)" value={replyShortcut} onChange={(e) => setReplyShortcut(e.target.value)} />
            <textarea className="form-input" style={{ gridColumn: '1 / -1' }} rows={2} placeholder="Message template in Bangla or English..." value={replyBody} onChange={(e) => setReplyBody(e.target.value)} required />
            <div>
              <button type="submit" className="btn btn-primary"><Plus size={14} /> Add Saved Reply</button>
            </div>
          </form>
          <div style={{ display: 'flex', flexDirection: 'column', gap: '8px' }}>
            {savedReplies.map((sr) => (
              <div key={sr.id} style={{ border: '1px solid var(--border)', borderRadius: '8px', padding: '10px', display: 'flex', justifyContent: 'space-between', gap: '12px' }}>
                <div>
                  <div style={{ fontWeight: 700, fontSize: '0.85rem' }}>{sr.title} {sr.shortcut && <span style={{ color: '#0d9488', fontFamily: 'monospace' }}>{sr.shortcut}</span>}</div>
                  <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginTop: '4px', whiteSpace: 'pre-wrap' }}>{sr.body}</div>
                </div>
                <button type="button" className="btn btn-secondary" style={{ color: '#dc2626', alignSelf: 'flex-start' }} onClick={() => setDeletingReply(sr)}>
                  <Trash2 size={14} />
                </button>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Automation Settings Tab */}
      {subTab === 'settings' && settings && (
        <form className="card" onSubmit={handleSaveSettings} style={{ padding: '16px', display: 'flex', flexDirection: 'column', gap: '12px', maxWidth: '720px' }}>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '12px' }}>
            <div>
              <label className="form-label">Store Lead Mode</label>
              <select className="form-input" value={settings.store_mode} onChange={(e) => setSettings({ ...settings, store_mode: e.target.value as 'RETAIL' | 'B2B' })}>
                <option value="B2B">B2B / Solutions (CCTV, IT, Interior)</option>
                <option value="RETAIL">Retail / E-commerce (Quick COD)</option>
              </select>
            </div>
            <div>
              <label className="form-label">Daily Email Limit</label>
              <input type="number" className="form-input" value={settings.daily_email_limit} onChange={(e) => setSettings({ ...settings, daily_email_limit: Number(e.target.value) })} />
            </div>
          </div>
          <label style={{ display: 'flex', alignItems: 'center', gap: '8px', fontSize: '0.82rem', fontWeight: 600 }}>
            <input type="checkbox" checked={settings.ai_enabled} onChange={(e) => setSettings({ ...settings, ai_enabled: e.target.checked })} />
            Enable AI First-Responder on new inquiries
          </label>
          <div>
            <label className="form-label">AI Brand Voice &amp; Rules</label>
            <textarea className="form-input" rows={3} value={settings.ai_brand_voice} onChange={(e) => setSettings({ ...settings, ai_brand_voice: e.target.value })} />
          </div>
          <div>
            <label className="form-label">Services / Products Summary (for AI grounding)</label>
            <textarea className="form-input" rows={2} value={settings.ai_services_summary} onChange={(e) => setSettings({ ...settings, ai_services_summary: e.target.value })} />
          </div>
          <div>
            <label className="form-label">Auto-Assignment Staff Email (Optional)</label>
            <input className="form-input" type="email" value={settings.auto_assign_default_email} onChange={(e) => setSettings({ ...settings, auto_assign_default_email: e.target.value })} />
          </div>
          <div>
            <button type="submit" className="btn btn-primary">Save Automation Settings</button>
          </div>
        </form>
      )}

      {/* New Lead Modal */}
      {showAddModal && (
        <div className="modal-overlay" style={{ zIndex: 999 }}>
          <form className="modal-content" onSubmit={handleCreateLead} style={{ maxWidth: '480px', background: '#fff', padding: '20px', display: 'flex', flexDirection: 'column', gap: '10px' }}>
            <h2 style={{ margin: 0, fontSize: '1.05rem', fontWeight: 800 }}>Add New Lead</h2>
            <input className="form-input" placeholder="Contact Name *" required value={newContactName} onChange={(e) => setNewContactName(e.target.value)} />
            <input className="form-input" placeholder="Company Name" value={newCompanyName} onChange={(e) => setNewCompanyName(e.target.value)} />
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '8px' }}>
              <input className="form-input" placeholder="Phone (01XXXXXXXXX)" value={newPhone} onChange={(e) => setNewPhone(e.target.value)} />
              <input className="form-input" type="email" placeholder="Email" value={newEmail} onChange={(e) => setNewEmail(e.target.value)} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '8px' }}>
              <input className="form-input" placeholder="Area (e.g. Savar, Gazipur)" value={newArea} onChange={(e) => setNewArea(e.target.value)} />
              <input className="form-input" placeholder="Service / Product Needed" value={newService} onChange={(e) => setNewService(e.target.value)} />
            </div>
            <textarea className="form-input" rows={2} placeholder="Notes" value={newNotes} onChange={(e) => setNewNotes(e.target.value)} />
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '8px', marginTop: '6px' }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowAddModal(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary">Create Lead</button>
            </div>
          </form>
        </div>
      )}

      <ConfirmDeleteModal
        isOpen={Boolean(deletingLead)}
        title="Delete Lead"
        itemType="Lead"
        itemName={deletingLead ? `${deletingLead.contact_name} (${deletingLead.lead_code})` : ''}
        warningMessage="This permanently deletes the lead and its entire conversation history."
        onClose={() => setDeletingLead(null)}
        onConfirm={async () => {
          if (!deletingLead) return;
          try {
            await deleteLead(deletingLead.id);
            setDeletingLead(null);
            setActiveLead(null);
            setSelectedId(null);
            flash('Lead deleted.');
            await loadList();
          } catch (err) {
            setError(describeError(err));
          }
        }}
      />

      <ConfirmDeleteModal
        isOpen={Boolean(deletingReply)}
        title="Delete Saved Reply"
        itemType="Saved Reply"
        itemName={deletingReply?.title || ''}
        warningMessage="This removes the quick-reply template from the inbox."
        onClose={() => setDeletingReply(null)}
        onConfirm={async () => {
          if (!deletingReply) return;
          try {
            await deleteSavedReply(deletingReply.id);
            setDeletingReply(null);
            flash('Saved reply deleted.');
            await loadList();
          } catch (err) {
            setError(describeError(err));
          }
        }}
      />
    </div>
  );
};
