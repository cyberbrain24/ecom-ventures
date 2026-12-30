/**
 * Client-side product comparison list (up to 3 items, stored per browser host in localStorage).
 * Works across IT hardware, gadgets, home decor, and service tier comparisons with zero DB overhead.
 */

export const MAX_COMPARE_ITEMS = 3;
const STORAGE_KEY = 'ecom_compare_slugs';

export interface CompareItem {
  slug: string;
  title: string;
  price: number;
  imageUrl?: string;
  brand?: string;
  specs?: Record<string, unknown>;
}

export function readCompareList(): CompareItem[] {
  if (typeof window === 'undefined') return [];
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.slice(0, MAX_COMPARE_ITEMS) : [];
  } catch {
    return [];
  }
}

export function addToCompare(item: CompareItem): CompareItem[] {
  const current = readCompareList().filter((p) => p.slug !== item.slug);
  const next = [item, ...current].slice(0, MAX_COMPARE_ITEMS);
  if (typeof window !== 'undefined') {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  }
  return next;
}

export function removeFromCompare(slug: string): CompareItem[] {
  const next = readCompareList().filter((p) => p.slug !== slug);
  if (typeof window !== 'undefined') {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  }
  return next;
}

export function clearCompareList(): void {
  if (typeof window !== 'undefined') {
    window.localStorage.removeItem(STORAGE_KEY);
  }
}
