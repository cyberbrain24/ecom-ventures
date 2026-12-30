'use client';

import React, { useState } from 'react';
import { ChevronDown, ChevronUp, SlidersHorizontal, X } from 'lucide-react';

export interface SpecFacetValue {
    value: string;
    count: number;
}

export interface SpecFacetGroup {
    key: string;
    label: string;
    group?: string;
    unit?: string;
    values: SpecFacetValue[];
}

interface SpecFacetSidebarProps {
    facets: SpecFacetGroup[];
    selected: Record<string, string[]>;
    onToggleValue: (facetKey: string, value: string) => void;
    onClearAll: () => void;
}

/**
 * Ryans.com-style multi-facet filter sidebar for universal stores:
 * works identically for IT specs (Processor, RAM, Storage, Display Size, Panel, Resolution)
 * and Fashion attributes (Size, Color, Fabric, Fit, Season).
 */
export const SpecFacetSidebar: React.FC<SpecFacetSidebarProps> = ({
    facets,
    selected,
    onToggleValue,
    onClearAll,
}) => {
    const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
    const activeCount = Object.values(selected).reduce((sum, list) => sum + list.length, 0);

    if (facets.length === 0) return null;

    return (
        <aside
            style={{
                border: '1px solid #e2e8f0',
                borderRadius: '8px',
                background: '#ffffff',
                overflow: 'hidden',
            }}
        >
            <div
                style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    padding: '10px 14px',
                    borderBottom: '1px solid #e2e8f0',
                    background: '#f8fafc',
                }}
            >
                <div style={{ display: 'flex', alignItems: 'center', gap: '6px', fontWeight: 700, fontSize: '0.84rem' }}>
                    <SlidersHorizontal size={14} />
                    <span>Filters {activeCount > 0 ? `(${activeCount})` : ''}</span>
                </div>
                {activeCount > 0 && (
                    <button
                        type="button"
                        onClick={onClearAll}
                        style={{
                            background: 'none',
                            border: 'none',
                            color: '#dc2626',
                            fontSize: '0.74rem',
                            fontWeight: 600,
                            cursor: 'pointer',
                            display: 'inline-flex',
                            alignItems: 'center',
                            gap: '3px',
                        }}
                    >
                        <X size={12} /> Clear
                    </button>
                )}
            </div>

            <div>
                {facets.map((facet) => {
                    const isOpen = !collapsed[facet.key];
                    const chosen = selected[facet.key] || [];
                    return (
                        <div key={facet.key} style={{ borderBottom: '1px solid #f1f5f9' }}>
                            <button
                                type="button"
                                onClick={() => setCollapsed((prev) => ({ ...prev, [facet.key]: isOpen }))}
                                style={{
                                    width: '100%',
                                    display: 'flex',
                                    alignItems: 'center',
                                    justifyContent: 'space-between',
                                    padding: '10px 14px',
                                    background: 'none',
                                    border: 'none',
                                    cursor: 'pointer',
                                    fontSize: '0.82rem',
                                    fontWeight: 700,
                                    color: '#0f172a',
                                    textAlign: 'left',
                                }}
                            >
                                <span>
                                    {facet.label}
                                    {facet.unit ? <span style={{ color: '#64748b', fontWeight: 500 }}> ({facet.unit})</span> : null}
                                </span>
                                {isOpen ? <ChevronUp size={14} /> : <ChevronDown size={14} />}
                            </button>

                            {isOpen && (
                                <div style={{ padding: '0 14px 10px', display: 'flex', flexDirection: 'column', gap: '6px' }}>
                                    {facet.values.map((item) => {
                                        const checked = chosen.includes(item.value);
                                        return (
                                            <label
                                                key={item.value}
                                                style={{
                                                    display: 'flex',
                                                    alignItems: 'center',
                                                    justifyContent: 'space-between',
                                                    fontSize: '0.8rem',
                                                    cursor: 'pointer',
                                                    color: checked ? '#0f172a' : '#334155',
                                                    fontWeight: checked ? 600 : 400,
                                                }}
                                            >
                                                <span style={{ display: 'flex', alignItems: 'center', gap: '7px' }}>
                                                    <input
                                                        type="checkbox"
                                                        checked={checked}
                                                        onChange={() => onToggleValue(facet.key, item.value)}
                                                    />
                                                    <span>{item.value}</span>
                                                </span>
                                                <span style={{ fontSize: '0.72rem', color: '#94a3b8' }}>({item.count})</span>
                                            </label>
                                        );
                                    })}
                                </div>
                            )}
                        </div>
                    );
                })}
            </div>
        </aside>
    );
};
