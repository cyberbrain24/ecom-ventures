import { authorizedRequest } from './api';

export type LocationType =
  | 'WAREHOUSE'
  | 'SHOWROOM'
  | 'BRANCH'
  | 'SITE'
  | 'VEHICLE'
  | 'RMA'
  | 'OTHER';

export interface InventoryLocation {
  id: string;
  code: string;
  name: string;
  location_type: LocationType;
  address: string;
  phone: string;
  is_default: boolean;
  is_active: boolean;
  sku_count: number;
  total_units: number;
}

export interface LocationStockItem {
  location_id: string;
  variant_id: string;
  sku: string;
  product_title: string;
  variant_title: string;
  quantity_available: number;
  quantity_reserved: number;
  bin_code: string;
}

export interface InventoryTransfer {
  id: string;
  transfer_number: string;
  from_location_id: string;
  from_location_name: string;
  to_location_id: string;
  to_location_name: string;
  variant_id: string;
  sku: string;
  product_title: string;
  qty: number;
  notes: string;
  performed_by: string;
  created_at: string;
}

export async function fetchInventoryLocations(): Promise<InventoryLocation[]> {
  return authorizedRequest<InventoryLocation[]>('/inventory/locations', { method: 'GET' });
}

export async function createInventoryLocation(payload: {
  code: string;
  name: string;
  location_type: LocationType;
  address?: string;
  phone?: string;
  is_default?: boolean;
}): Promise<InventoryLocation> {
  return authorizedRequest<InventoryLocation>('/inventory/locations', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function deleteInventoryLocation(locationId: string): Promise<void> {
  await authorizedRequest<{ deleted: boolean }>(
    `/inventory/locations/${encodeURIComponent(locationId)}`,
    { method: 'DELETE' }
  );
}

export async function fetchLocationStock(locationId: string, search = ''): Promise<LocationStockItem[]> {
  const q = search ? `?search=${encodeURIComponent(search)}` : '';
  return authorizedRequest<LocationStockItem[]>(
    `/inventory/locations/${encodeURIComponent(locationId)}/stock${q}`,
    { method: 'GET' }
  );
}

export async function fetchInventoryTransfers(): Promise<InventoryTransfer[]> {
  return authorizedRequest<InventoryTransfer[]>('/inventory/transfers', { method: 'GET' });
}

export async function transferInventoryStock(payload: {
  from_location_id: string;
  to_location_id: string;
  variant_id: string;
  qty: number;
  notes?: string;
}): Promise<{ id: string; transfer_number: string }> {
  return authorizedRequest('/inventory/transfers', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}
