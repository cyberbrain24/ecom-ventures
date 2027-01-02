'use client';

import React, { useState } from 'react';
import { CheckCircle2, AlertCircle, Send } from 'lucide-react';

export default function ContactPage() {
  const [contactName, setContactName] = useState('');
  const [companyName, setCompanyName] = useState('');
  const [phone, setPhone] = useState('');
  const [email, setEmail] = useState('');
  const [area, setArea] = useState('');
  const [serviceNeeded, setServiceNeeded] = useState('');
  const [message, setMessage] = useState('');
  const [websiteTrap, setWebsiteTrap] = useState(''); // Honeypot spam trap

  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [leadCode, setLeadCode] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    if (!phone.trim() && !email.trim()) {
      setError('Please provide either a phone number or an email address so we can reply.');
      return;
    }
    setSubmitting(true);
    try {
      const res = await fetch('/api/v1/storefront/leads/contact', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          contact_name: contactName.trim(),
          company_name: companyName.trim(),
          phone: phone.trim(),
          email: email.trim(),
          area: area.trim(),
          service_needed: serviceNeeded.trim(),
          message: message.trim(),
          website: websiteTrap,
        }),
      });
      const payload = await res.json().catch(() => null);
      if (!res.ok || !payload?.data?.saved) {
        throw new Error(payload?.detail || 'We could not save your inquiry. Please try again.');
      }
      setLeadCode(payload.data.lead_code || 'SAVED');
      setContactName('');
      setCompanyName('');
      setPhone('');
      setEmail('');
      setArea('');
      setServiceNeeded('');
      setMessage('');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'We could not save your inquiry. Please try again.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <main className="max-w-2xl mx-auto px-4 py-12">
      <h1 className="text-2xl font-bold text-slate-900">Contact &amp; Inquiry</h1>
      <p className="text-sm text-slate-600 mt-1">
        Send us your product question, quotation request, or service inquiry. Our team will follow up directly.
      </p>

      {leadCode && (
        <div role="status" className="mt-6 rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-800 flex items-start gap-2.5">
          <CheckCircle2 className="h-5 w-5 shrink-0 mt-0.5 text-emerald-600" />
          <div>
            <p className="font-semibold">Inquiry saved successfully!</p>
            <p className="text-xs mt-1">Reference ID: <span className="font-mono font-bold">{leadCode}</span></p>
          </div>
        </div>
      )}

      {error && (
        <div role="alert" className="mt-6 rounded-lg border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800 flex items-start gap-2.5">
          <AlertCircle className="h-5 w-5 shrink-0 mt-0.5 text-rose-600" />
          <span>{error}</span>
        </div>
      )}

      <form onSubmit={handleSubmit} className="mt-6 space-y-4 rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        {/* Hidden honeypot field to block spam bots */}
        <div className="hidden" aria-hidden="true">
          <label htmlFor="website">Website</label>
          <input
            id="website"
            name="website"
            type="text"
            tabIndex={-1}
            autoComplete="off"
            value={websiteTrap}
            onChange={(e) => setWebsiteTrap(e.target.value)}
          />
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-xs font-semibold text-slate-700 mb-1">Full Name *</label>
            <input
              type="text"
              required
              value={contactName}
              onChange={(e) => setContactName(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-teal-600 focus:outline-none"
              placeholder="Your name"
            />
          </div>
          <div>
            <label className="block text-xs font-semibold text-slate-700 mb-1">Company / Organization</label>
            <input
              type="text"
              value={companyName}
              onChange={(e) => setCompanyName(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-teal-600 focus:outline-none"
              placeholder="Optional"
            />
          </div>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-xs font-semibold text-slate-700 mb-1">Phone Number</label>
            <input
              type="tel"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-teal-600 focus:outline-none"
              placeholder="01XXXXXXXXX"
            />
          </div>
          <div>
            <label className="block text-xs font-semibold text-slate-700 mb-1">Email Address</label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-teal-600 focus:outline-none"
              placeholder="you@company.com"
            />
          </div>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-xs font-semibold text-slate-700 mb-1">Area / Location</label>
            <input
              type="text"
              value={area}
              onChange={(e) => setArea(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-teal-600 focus:outline-none"
              placeholder="e.g. Dhaka, Savar, Gazipur"
            />
          </div>
          <div>
            <label className="block text-xs font-semibold text-slate-700 mb-1">Product / Service Needed</label>
            <input
              type="text"
              value={serviceNeeded}
              onChange={(e) => setServiceNeeded(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-teal-600 focus:outline-none"
              placeholder="e.g. CCTV, Networking, Order Inquiry"
            />
          </div>
        </div>

        <div>
          <label className="block text-xs font-semibold text-slate-700 mb-1">Message / Details *</label>
          <textarea
            required
            rows={4}
            value={message}
            onChange={(e) => setMessage(e.target.value)}
            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-teal-600 focus:outline-none"
            placeholder="Tell us what you need, quantity or job size, and timeline..."
          />
        </div>

        <button
          type="submit"
          disabled={submitting}
          className="inline-flex items-center justify-center gap-2 rounded-lg bg-teal-600 hover:bg-teal-700 px-5 py-2.5 text-sm font-semibold text-white disabled:opacity-50 transition"
        >
          <Send className="h-4 w-4" />
          {submitting ? 'Sending...' : 'Send Inquiry'}
        </button>
      </form>
    </main>
  );
}
