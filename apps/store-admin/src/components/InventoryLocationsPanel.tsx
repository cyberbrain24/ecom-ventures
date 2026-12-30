import React, { useCallback, useEffect, useState } from 'react';
import { MapPin, Plus, ArrowLeftRight, Trash2 } from 'lucide-react';
import {
  InventoryLocation,
  InventoryTransfer,
  LocationStockItem,
  LocationType,
  createInventoryLocation,
  deleteInventoryLocation,
  fetchInventoryLocations,
  fetchInventoryTransfers,
  fetchLocationStock,
  transferInventoryStock,
} from '../lib/inventory-locations-api';
import { InventoryItem } from '../lib/inventory-api';
import { describeError } from '../lib/format';
import { ConfirmDeleteModal } from './ConfirmDeleteModal';

interface InventoryLocationsPanelProps {
  variants: InventoryItem[];
  onSynced?: () => void;
}

const LOCATION_TYPES: LocationType[] = [
  'WAREHOUSE',
  'SHOWROOM',
  'BRANCH',
  'SITE',
  'VEHICLE',
  'RMA',
  'OTHER',
];

export const InventoryLocationsPanel: React.FC<InventoryLocationsPanelProps> = ({ variants, onSynced }) => {
  const [locations, setLocations] = useState<InventoryLocation[]>([]);
  const [transfers, setTransfers] = useState<InventoryTransfer[]>([]);
  const [selectedLocId, setSelectedLocId] = useState<string>('');
  const [locStock, setLocStock] = useState<LocationStockItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  // Create location form
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [locType, setLocType] = useState<LocationType>('BRANCH');
  const [address, setAddress] = useState('');
  const [phone, setPhone] = useState('');
  const [isDefault, setIsDefault] = useState(false);

  // Transfer form
  const [fromId, setFromId] = useState('');
  const [toId, setToId] = useState('');
  const [variantId, setVariantId] = useState('');
  const [qty, setQty] = useState('1');
  const [notes, setNotes] = useState('');

  // Delete modal
  const [deleteTarget, setDeleteTarget] = useState<InventoryLocation | null>(null);

  const loadAll = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [locs, trfs] = await Promise.all([fetchInventoryLocations(), fetchInventoryTransfers()]);
      const safeLocs = Array.isArray(locs) ? locs : [];
      setLocations(safeLocs);
      setTransfers(Array.isArray(trfs) ? trfs : []);
      if (safeLocs.length > 0 && !selectedLocId) {
        setSelectedLocId(safeLocs[0].id);
      }
      if (safeLocs.length > 0 && !fromId) {
        setFromId(safeLocs[0].id);
      }
      if (safeLocs.length > 1 && !toId) {
        setToId(safeLocs[1].id);
      }
      if (variants.length > 0 && !variantId) {
        setVariantId(variants[0].variant_id);
      }
    } catch (err) {
      setError(describeError(err));
    } finally {
      setLoading(false);
    }
  }, [selectedLocId, fromId, toId, variantId, variants]);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  useEffect(() => {
    if (!selectedLocId) {
      setLocStock([]);
      return;
    }
    void fetchLocationStock(selectedLocId)
      .then((list) => setLocStock(Array.isArray(list) ? list : []))
      .catch(() => setLocStock([]));
  }, [selectedLocId]);

  const handleCreateLocation = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!code.trim() || !name.trim()) return;
    setError(null);
    setNotice(null);
    try {
      await createInventoryLocation({
        code: code.trim(),
        name: name.trim(),
        location_type: locType,
        address: address.trim(),
        phone: phone.trim(),
        is_default: isDefault,
      });
      setCode('');
      setName('');
      setAddress('');
      setPhone('');
      setIsDefault(false);
      setNotice('Inventory location created.');
      await loadAll();
    } catch (err) {
      setError(describeError(err));
    }
  };

  const handleTransfer = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!fromId || !toId || !variantId) return;
    setError(null);
    setNotice(null);
    try {
      const res = await transferInventoryStock({
        from_location_id: fromId,
        to_location_id: toId,
        variant_id: variantId,
        qty: Number(qty) || 1,
        notes: notes.trim(),
      });
      setNotes('');
      setNotice(`Transfer ${res.transfer_number} completed.`);
      await loadAll();
      if (selectedLocId) {
        const list = await fetchLocationStock(selectedLocId);
        setLocStock(Array.isArray(list) ? list : []);
      }
      onSynced?.();
    } catch (err) {
      setError(describeError(err));
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
      {error && <div className="notice notice-error" role="alert">{error}</div>}
      {notice && <div className="notice notice-success">{notice}</div>}

      <div className="card">
        <div className="card-header">
          <div className="card-title" style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
            <MapPin size={15} /> Warehouses, Showrooms &amp; Site Stock ({locations.length})
          </div>
        </div>
        <form
          onSubmit={(e) => void handleCreateLocation(e)}
          style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
        >
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">Code</label>
            <input className="form-input" placeholder="e.g. BR-IDB" value={code} onChange={(e) => setCode(e.target.value)} required />
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">Location Name</label>
            <input className="form-input" placeholder="IDB Bhaban Branch" value={name} onChange={(e) => setName(e.target.value)} required />
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">Type</label>
            <select className="form-select" value={locType} onChange={(e) => setLocType(e.target.value as LocationType)}>
              {LOCATION_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
            </select>
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">Address</label>
            <input className="form-input" placeholder="Optional" value={address} onChange={(e) => setAddress(e.target.value)} />
          </div>
          <label style={{ fontSize: '0.8rem', display: 'flex', alignItems: 'center', gap: '6px', height: '36px' }}>
            <input type="checkbox" checked={isDefault} onChange={(e) => setIsDefault(e.target.checked)} />
            Default
          </label>
          <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
            <Plus size={13} /> Add Location
          </button>
        </form>

        <div className="table-container">
          <table className="data-table">
            <thead>
              <tr><th>Code</th><th>Name</th><th>Type</th><th>SKUs</th><th>Units</th><th>Flags</th><th>Action</th></tr>
            </thead>
            <tbody>
              {loading && <tr><td colSpan={7} className="notice-empty">Loading locations...</td></tr>}
              {!loading && locations.map((loc) => (
                <tr key={loc.id} style={selectedLocId === loc.id ? { background: 'var(--primary-light)' } : undefined}>
                  <td className="mono" style={{ fontWeight: 700 }}>{loc.code}</td>
                  <td style={{ fontWeight: 600 }}>{loc.name}</td>
                  <td><span className="badge badge-outline">{loc.location_type}</span></td>
                  <td>{loc.sku_count}</td>
                  <td style={{ fontWeight: 700 }}>{loc.total_units}</td>
                  <td>{loc.is_default ? <span className="badge badge-active">Default</span> : <span className="badge badge-outline">{loc.is_active ? 'Active' : 'Inactive'}</span>}</td>
                  <td style={{ display: 'flex', gap: '6px' }}>
                    <button type="button" className="btn btn-secondary btn-sm" onClick={() => setSelectedLocId(loc.id)}>View Stock</button>
                    {!loc.is_default && (
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => setDeleteTarget(loc)}>
                        <Trash2 size={12} />
                      </button>
                    )}
                  </td>
                </tr>
              ))}
              {!loading && locations.length === 0 && (
                <tr><td colSpan={7} className="notice-empty">No locations configured yet.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      {selectedLocId && (
        <div className="card">
          <div className="card-header">
            <div className="card-title">
              Stock at {locations.find((l) => l.id === selectedLocId)?.name || 'Selected Location'} ({locStock.length})
            </div>
          </div>
          <div className="table-container">
            <table className="data-table">
              <thead>
                <tr><th>Product</th><th>SKU</th><th>Bin</th><th>Available</th><th>Reserved</th></tr>
              </thead>
              <tbody>
                {locStock.map((it) => (
                  <tr key={it.variant_id}>
                    <td style={{ fontWeight: 600 }}>{it.product_title} <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>{it.variant_title}</span></td>
                    <td className="mono">{it.sku || '—'}</td>
                    <td className="mono">{it.bin_code || '—'}</td>
                    <td style={{ fontWeight: 700 }}>{it.quantity_available}</td>
                    <td>{it.quantity_reserved}</td>
                  </tr>
                ))}
                {locStock.length === 0 && (
                  <tr><td colSpan={5} className="notice-empty">No stock balances recorded at this location yet.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      <div className="card">
        <div className="card-header">
          <div className="card-title" style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
            <ArrowLeftRight size={15} /> Inter-Location Stock Transfer
          </div>
        </div>
        <form
          onSubmit={(e) => void handleTransfer(e)}
          style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(145px, 1fr))', gap: '8px', marginBottom: '12px', alignItems: 'end' }}
        >
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">From Location</label>
            <select className="form-select" value={fromId} onChange={(e) => setFromId(e.target.value)} required>
              <option value="">Select source...</option>
              {locations.map((l) => <option key={l.id} value={l.id}>{l.name} ({l.code})</option>)}
            </select>
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">To Location</label>
            <select className="form-select" value={toId} onChange={(e) => setToId(e.target.value)} required>
              <option value="">Select destination...</option>
              {locations.map((l) => <option key={l.id} value={l.id}>{l.name} ({l.code})</option>)}
            </select>
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">SKU / Variant</label>
            <select className="form-select" value={variantId} onChange={(e) => setVariantId(e.target.value)} required>
              <option value="">Select SKU...</option>
              {variants.map((v) => <option key={v.variant_id} value={v.variant_id}>{v.product_title} ({v.sku})</option>)}
            </select>
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">Qty</label>
            <input className="form-input" type="number" min="1" value={qty} onChange={(e) => setQty(e.target.value)} required />
          </div>
          <div className="form-group" style={{ margin: 0 }}>
            <label className="form-label">Notes</label>
            <input className="form-input" placeholder="Transfer reason" value={notes} onChange={(e) => setNotes(e.target.value)} />
          </div>
          <button type="submit" className="btn btn-primary btn-sm" style={{ height: '36px' }}>
            Transfer Stock
          </button>
        </form>

        <div className="table-container">
          <table className="data-table">
            <thead>
              <tr><th>Transfer #</th><th>Product / SKU</th><th>From → To</th><th>Qty</th><th>Date</th></tr>
            </thead>
            <tbody>
              {transfers.map((tr) => (
                <tr key={tr.id}>
                  <td className="mono">{tr.transfer_number}</td>
                  <td><strong>{tr.product_title}</strong> <span className="mono" style={{ fontSize: '0.73rem' }}>{tr.sku}</span></td>
                  <td>{tr.from_location_name} → <strong>{tr.to_location_name}</strong></td>
                  <td style={{ fontWeight: 700 }}>{tr.qty}</td>
                  <td className="mono" style={{ fontSize: '0.75rem' }}>{new Date(tr.created_at).toLocaleString()}</td>
                </tr>
              ))}
              {transfers.length === 0 && (
                <tr><td colSpan={5} className="notice-empty">No inter-location transfers yet.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      <ConfirmDeleteModal
        isOpen={deleteTarget !== null}
        itemType="Inventory Location"
        itemName={deleteTarget ? `${deleteTarget.name} (${deleteTarget.code})` : ''}
        warningMessage="Only empty, non-default locations can be removed."
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => {
          if (!deleteTarget) return;
          const id = deleteTarget.id;
          setDeleteTarget(null);
          void deleteInventoryLocation(id)
            .then(() => {
              setNotice('Location deleted.');
              return loadAll();
            })
            .catch((err) => setError(describeError(err)));
        }}
      />
    </div>
  );
};
