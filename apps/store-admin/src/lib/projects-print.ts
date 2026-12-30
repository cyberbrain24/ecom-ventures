import { Challan, Project, ProjectContact, ProjectItem, PurchaseOrder } from './projects-api';

function esc(value: string | number | undefined | null): string {
  return String(value ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function fmt(currency: string, n: number): string {
  const sym = currency === 'BDT' ? '৳' : `${currency} `;
  return `${sym}${Number(n || 0).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

function openPrintDoc(title: string, bodyHtml: string): void {
  const win = window.open('', '_blank', 'width=900,height=720');
  if (!win) return;
  win.document.open();
  win.document.write(`<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>${esc(title)}</title>
  <style>
    * { box-sizing: border-box; }
    body { font-family: Arial, Helvetica, sans-serif; color: #111827; margin: 28px; font-size: 12px; line-height: 1.45; }
    .hdr { display: flex; justify-content: space-between; align-items: flex-start; border-bottom: 2px solid #111827; padding-bottom: 12px; margin-bottom: 16px; }
    .brand { font-size: 20px; font-weight: 800; letter-spacing: -0.02em; }
    .doc-title { font-size: 16px; font-weight: 800; text-transform: uppercase; text-align: right; }
    .meta { font-size: 11px; color: #4b5563; margin-top: 2px; text-align: right; }
    .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; margin-bottom: 16px; }
    .box { border: 1px solid #d1d5db; border-radius: 4px; padding: 10px 12px; }
    .box-title { font-size: 10px; font-weight: 700; text-transform: uppercase; color: #6b7280; margin-bottom: 4px; }
    table { width: 100%; border-collapse: collapse; margin-bottom: 14px; }
    th, td { border: 1px solid #d1d5db; padding: 7px 8px; text-align: left; vertical-align: top; }
    th { background: #f3f4f6; font-size: 10px; text-transform: uppercase; font-weight: 700; }
    .num { text-align: right; font-variant-numeric: tabular-nums; white-space: nowrap; }
    .totals { width: 290px; margin-left: auto; margin-bottom: 18px; }
    .totals td { padding: 5px 8px; }
    .totals .grand td { font-weight: 800; font-size: 13px; background: #f3f4f6; }
    .terms { border: 1px solid #e5e7eb; padding: 10px 12px; font-size: 11px; color: #374151; margin-bottom: 24px; white-space: pre-wrap; }
    .sigs { display: grid; grid-template-columns: repeat(3, 1fr); gap: 28px; margin-top: 46px; }
    .sig { border-top: 1px solid #111827; padding-top: 6px; text-align: center; font-size: 11px; font-weight: 700; }
    .no-print { text-align: right; margin-bottom: 12px; }
    @media print { .no-print { display: none; } body { margin: 14mm; } }
  </style>
</head>
<body>
  <div class="no-print"><button onclick="window.print()" style="padding:7px 16px;font-weight:700;cursor:pointer;">Print / Save PDF</button></div>
  ${bodyHtml}
</body>
</html>`);
  win.document.close();
}

export function printProjectBOQ(
  storeName: string,
  currency: string,
  project: Project,
  contacts: ProjectContact[],
  items: ProjectItem[],
  vatPct = 0
): void {
  const active = items.filter((it) => !(it.is_variation && it.variation_status === 'REJECTED'));
  const subtotal = active.reduce((sum, it) => sum + it.qty * it.quoted_unit_price, 0);
  const vat = (subtotal * vatPct) / 100;
  const grand = subtotal + vat;
  const primaryContact = contacts[0];

  const rows = active
    .map(
      (it, idx) => `
      <tr>
        <td class="num">${idx + 1}</td>
        <td><strong>${esc(it.description)}</strong>${it.brand || it.model ? `<div style="color:#4b5563;font-size:10px;">${esc([it.brand, it.model].filter(Boolean).join(' · '))}</div>` : ''}</td>
        <td>${esc(it.line_type)}</td>
        <td class="num">${esc(it.qty)} ${esc(it.unit)}</td>
        <td class="num">${esc(fmt(currency, it.quoted_unit_price))}</td>
        <td class="num">${esc(fmt(currency, it.qty * it.quoted_unit_price))}</td>
      </tr>`
    )
    .join('');

  const html = `
    <div class="hdr">
      <div>
        <div class="brand">${esc(storeName)}</div>
        <div style="font-size:11px;color:#4b5563;">Enterprise Solutions &amp; Project Division</div>
      </div>
      <div>
        <div class="doc-title">Quotation / BOQ</div>
        <div class="meta">Ref: ${esc(project.project_number)}</div>
        <div class="meta">Date: ${esc(new Date().toLocaleDateString('en-GB'))}</div>
      </div>
    </div>
    <div class="grid">
      <div class="box">
        <div class="box-title">Client / Organization</div>
        <div><strong>${esc(project.company_name || '—')}</strong></div>
        <div>${esc(project.company_address || project.site_address || '—')}</div>
        ${primaryContact ? `<div style="margin-top:4px;font-size:11px;">Attn: ${esc(primaryContact.name)}${primaryContact.phone ? ` (${esc(primaryContact.phone)})` : ''}</div>` : ''}
      </div>
      <div class="box">
        <div class="box-title">Project Information</div>
        <div><strong>${esc(project.name)}</strong></div>
        <div>Type: ${esc(project.project_type)} · Status: ${esc(project.status)}</div>
        <div>Site: ${esc(project.site_address || 'Same as office')}</div>
        ${project.deadline ? `<div>Target Completion: ${esc(project.deadline)}</div>` : ''}
      </div>
    </div>
    <table>
      <thead>
        <tr><th class="num" style="width:36px;">SL</th><th>Item Description / Spec</th><th style="width:90px;">Category</th><th class="num" style="width:88px;">Qty</th><th class="num" style="width:110px;">Unit Price</th><th class="num" style="width:120px;">Line Total</th></tr>
      </thead>
      <tbody>${rows || '<tr><td colspan="6" style="text-align:center;">No BOQ items listed.</td></tr>'}</tbody>
    </table>
    <table class="totals">
      <tr><td>Subtotal</td><td class="num">${esc(fmt(currency, subtotal))}</td></tr>
      ${vatPct > 0 ? `<tr><td>VAT (${esc(vatPct)}%)</td><td class="num">${esc(fmt(currency, vat))}</td></tr>` : ''}
      <tr class="grand"><td>Grand Total</td><td class="num">${esc(fmt(currency, grand))}</td></tr>
      <tr><td style="font-size:10px;color:#4b5563;">Retention Hold (${esc(project.retention_pct)}%)</td><td class="num" style="font-size:10px;color:#4b5563;">${esc(fmt(currency, (grand * project.retention_pct) / 100))}</td></tr>
    </table>
    ${project.terms ? `<div class="terms"><strong>Terms &amp; Conditions:</strong>\n${esc(project.terms)}</div>` : ''}
    <div class="sigs">
      <div class="sig">Prepared By</div>
      <div class="sig">Authorized Signature</div>
      <div class="sig">Client Acceptance &amp; Seal</div>
    </div>`;

  openPrintDoc(`BOQ-${project.project_number}`, html);
}

export function printPurchaseOrder(
  storeName: string,
  currency: string,
  project: Project,
  po: PurchaseOrder
): void {
  const rows = po.items
    .map(
      (it, idx) => `
      <tr>
        <td class="num">${idx + 1}</td>
        <td>${esc(it.description || it.item_id)}</td>
        <td class="num">${esc(it.qty)}</td>
        <td class="num">${esc(fmt(currency, it.unit_cost))}</td>
        <td class="num">${esc(fmt(currency, it.line_total))}</td>
      </tr>`
    )
    .join('');

  const html = `
    <div class="hdr">
      <div>
        <div class="brand">${esc(storeName)}</div>
        <div style="font-size:11px;color:#4b5563;">Procurement &amp; Supply Chain</div>
      </div>
      <div>
        <div class="doc-title">Purchase Order</div>
        <div class="meta">PO #: ${esc(po.po_number)}</div>
        <div class="meta">Project: ${esc(project.project_number)}</div>
      </div>
    </div>
    <div class="grid">
      <div class="box">
        <div class="box-title">Supplier</div>
        <div><strong>${esc(po.supplier_name)}</strong></div>
        <div>Status: ${esc(po.status)}</div>
      </div>
      <div class="box">
        <div class="box-title">Delivery Site</div>
        <div><strong>${esc(project.name)}</strong></div>
        <div>${esc(project.site_address || project.company_address || '—')}</div>
        ${po.expected_date ? `<div>Expected: ${esc(po.expected_date)}</div>` : ''}
      </div>
    </div>
    <table>
      <thead><tr><th class="num" style="width:36px;">SL</th><th>Item Description</th><th class="num" style="width:90px;">Qty</th><th class="num" style="width:120px;">Unit Cost</th><th class="num" style="width:125px;">Line Total</th></tr></thead>
      <tbody>${rows}</tbody>
    </table>
    <table class="totals">
      <tr class="grand"><td>Total PO Value</td><td class="num">${esc(fmt(currency, po.total_amount))}</td></tr>
    </table>
    ${po.notes ? `<div class="terms"><strong>Notes:</strong>\n${esc(po.notes)}</div>` : ''}
    <div class="sigs">
      <div class="sig">Prepared By</div>
      <div class="sig">Approved By</div>
      <div class="sig">Supplier Confirmation</div>
    </div>`;

  openPrintDoc(po.po_number, html);
}

export function printDeliveryChallan(
  storeName: string,
  project: Project,
  challan: Challan
): void {
  const rows = challan.items
    .map(
      (it, idx) => `
      <tr>
        <td class="num">${idx + 1}</td>
        <td>${esc(it.description || it.item_id)}</td>
        <td class="num">${esc(it.qty)}</td>
        <td>${esc(it.note || '—')}</td>
      </tr>`
    )
    .join('');

  const html = `
    <div class="hdr">
      <div>
        <div class="brand">${esc(storeName)}</div>
        <div style="font-size:11px;color:#4b5563;">Site Logistics &amp; Dispatch</div>
      </div>
      <div>
        <div class="doc-title">Delivery Challan (${esc(challan.direction)})</div>
        <div class="meta">Challan #: ${esc(challan.challan_number)}</div>
        <div class="meta">Date: ${esc(challan.challan_date)}</div>
      </div>
    </div>
    <div class="grid">
      <div class="box">
        <div class="box-title">Deliver To</div>
        <div><strong>${esc(project.company_name || project.name)}</strong></div>
        <div>${esc(project.site_address || project.company_address || '—')}</div>
      </div>
      <div class="box">
        <div class="box-title">Dispatch Details</div>
        <div>Project Ref: <strong>${esc(project.project_number)}</strong></div>
        <div>Vehicle / Carrier: ${esc(challan.vehicle_info || '—')}</div>
        <div>Received By: ${esc(challan.received_by || '—')}</div>
      </div>
    </div>
    <table>
      <thead><tr><th class="num" style="width:36px;">SL</th><th>Item Description</th><th class="num" style="width:90px;">Qty</th><th style="width:200px;">Remarks</th></tr></thead>
      <tbody>${rows}</tbody>
    </table>
    ${challan.notes ? `<div class="terms"><strong>Notes:</strong>\n${esc(challan.notes)}</div>` : ''}
    <div class="sigs">
      <div class="sig">Store / Dispatched By</div>
      <div class="sig">Carrier / Driver</div>
      <div class="sig">Client Site Receiver &amp; Seal</div>
    </div>`;

  openPrintDoc(`${project.project_number}-${challan.challan_number}`, html);
}
