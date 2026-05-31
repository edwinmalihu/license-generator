import { useEffect, useState } from 'react';
import { useAuth } from '../lib/auth';
import { api } from '../lib/api';

interface License {
  id: number;
  key: string;
  tier: string;
  duration_days: number;
  is_used: boolean;
  is_expired: boolean;
  used_by_device: string | null;
  used_at: string | null;
  client_name: string | null;
  created_at: string;
}

interface Paginated {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

export default function LicensesPage() {
  const { token } = useAuth();
  const [licenses, setLicenses] = useState<License[]>([]);
  const [pagination, setPagination] = useState<Paginated | null>(null);
  const [loading, setLoading] = useState(true);
  const [tier, setTier] = useState('');
  const [status, setStatus] = useState('');
  const [page, setPage] = useState(1);

  const fetchLicenses = () => {
    setLoading(true);
    const params = new URLSearchParams({ page: String(page), limit: '15' });
    if (tier) params.set('tier', tier);
    if (status) params.set('status', status);

    api<{ data: License[]; pagination: Paginated }>(`/api/admin/licenses?${params}`, { token })
      .then(res => { setLicenses(res.data ?? []); setPagination(res.pagination); })
      .finally(() => setLoading(false));
  };

  useEffect(() => { fetchLicenses(); }, [page, tier, status]);

  function getStatusBadge(l: License) {
    if (l.is_expired) {
      return { bg: '#fef2f2', color: '#dc2626', label: 'Expired' };
    }
    if (l.is_used) {
      return { bg: '#dcfce7', color: '#166534', label: 'Active' };
    }
    return { bg: '#f1f5f9', color: '#64748b', label: 'Unused' };
  }

  return (
    <div>
      <h1 style={{ fontSize: 24, fontWeight: 700, color: '#0f172a', marginBottom: 24 }}>Licenses</h1>

      <div style={{ display: 'flex', gap: 12, marginBottom: 20 }}>
        <select value={tier} onChange={e => { setTier(e.target.value); setPage(1); }}
          style={{ padding: '8px 12px', border: '1px solid #d1d5db', borderRadius: 8, fontSize: 13, outline: 'none' }}>
          <option value="">All Tiers</option>
          <option value="trial">Trial</option>
          <option value="enterprise">Enterprise</option>
        </select>
        <select value={status} onChange={e => { setStatus(e.target.value); setPage(1); }}
          style={{ padding: '8px 12px', border: '1px solid #d1d5db', borderRadius: 8, fontSize: 13, outline: 'none' }}>
          <option value="">All Status</option>
          <option value="unused">Unused</option>
          <option value="active">Active</option>
          <option value="expired">Expired</option>
        </select>
      </div>

      <div style={{ background: '#fff', borderRadius: 10, boxShadow: '0 1px 3px rgba(0,0,0,0.08)', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
          <thead>
            <tr style={{ borderBottom: '1px solid #e2e8f0', background: '#f8fafc' }}>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Key</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Tier</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Duration</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Status</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Client</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Device</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Created</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr><td colSpan={7} style={{ padding: 20, textAlign: 'center', color: '#94a3b8' }}>Loading...</td></tr>
            ) : licenses.length === 0 ? (
              <tr><td colSpan={7} style={{ padding: 20, textAlign: 'center', color: '#94a3b8' }}>No licenses found</td></tr>
            ) : licenses.map(l => {
              const badge = getStatusBadge(l);
              return (
                <tr key={l.id} style={{ borderBottom: '1px solid #f1f5f9' }}>
                  <td style={{ padding: '10px 14px', fontFamily: 'monospace', fontSize: 12 }}>{l.key}</td>
                  <td style={{ padding: '10px 14px' }}>
                    <span style={{
                      padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                      background: l.tier === 'trial' ? '#fef3c7' : '#dbeafe',
                      color: l.tier === 'trial' ? '#92400e' : '#1e40af',
                    }}>{l.tier}</span>
                  </td>
                  <td style={{ padding: '10px 14px', color: '#334155' }}>{l.duration_days}d</td>
                  <td style={{ padding: '10px 14px' }}>
                    <span style={{
                      padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                      background: badge.bg, color: badge.color,
                    }}>{badge.label}</span>
                  </td>
                  <td style={{ padding: '10px 14px', color: '#334155' }}>{l.client_name || '-'}</td>
                  <td style={{ padding: '10px 14px', fontFamily: 'monospace', fontSize: 11, color: '#64748b', maxWidth: 160, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{l.used_by_device || '-'}</td>
                  <td style={{ padding: '10px 14px', color: '#64748b' }}>{l.created_at}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      {pagination && pagination.total_pages > 1 && (
        <div style={{ display: 'flex', justifyContent: 'center', gap: 8, marginTop: 16 }}>
          <button disabled={page <= 1} onClick={() => setPage(p => p - 1)}
            style={{ padding: '6px 14px', border: '1px solid #d1d5db', borderRadius: 6, background: '#fff', cursor: page <= 1 ? 'not-allowed' : 'pointer', fontSize: 13, opacity: page <= 1 ? 0.5 : 1 }}>Prev</button>
          <span style={{ padding: '6px 14px', fontSize: 13, color: '#64748b' }}>Page {pagination.page} of {pagination.total_pages}</span>
          <button disabled={page >= pagination.total_pages} onClick={() => setPage(p => p + 1)}
            style={{ padding: '6px 14px', border: '1px solid #d1d5db', borderRadius: 6, background: '#fff', cursor: page >= pagination.total_pages ? 'not-allowed' : 'pointer', fontSize: 13, opacity: page >= pagination.total_pages ? 0.5 : 1 }}>Next</button>
        </div>
      )}
    </div>
  );
}
