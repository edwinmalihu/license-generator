import { useEffect, useState } from 'react';
import { useAuth } from '../lib/auth';
import { api } from '../lib/api';

interface HistoryEntry {
  id: number;
  key: string;
  tier: string;
  device_fingerprint: string;
  client_name: string | null;
  action: string;
  expires_at: string;
  ip_address: string | null;
  created_at: string;
}

interface Paginated {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

export default function HistoryPage() {
  const { token } = useAuth();
  const [history, setHistory] = useState<HistoryEntry[]>([]);
  const [pagination, setPagination] = useState<Paginated | null>(null);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [searchKey, setSearchKey] = useState('');
  const [searchDevice, setSearchDevice] = useState('');

  const fetchHistory = () => {
    setLoading(true);
    const params = new URLSearchParams({ page: String(page), limit: '15' });
    if (searchKey) params.set('key', searchKey);
    if (searchDevice) params.set('device', searchDevice);

    api<{ data: HistoryEntry[]; pagination: Paginated }>(`/api/admin/history?${params}`, { token })
      .then(res => { setHistory(res.data ?? []); setPagination(res.pagination); })
      .finally(() => setLoading(false));
  };

  useEffect(() => { fetchHistory(); }, [page]);

  const handleSearch = () => { setPage(1); fetchHistory(); };

  return (
    <div>
      <h1 style={{ fontSize: 24, fontWeight: 700, color: '#0f172a', marginBottom: 24 }}>Activation History</h1>

      <div style={{ display: 'flex', gap: 12, marginBottom: 20 }}>
        <input type="text" value={searchKey} onChange={e => setSearchKey(e.target.value)} placeholder="Search by key..."
          style={{ padding: '8px 12px', border: '1px solid #d1d5db', borderRadius: 8, fontSize: 13, outline: 'none', width: 220 }} />
        <input type="text" value={searchDevice} onChange={e => setSearchDevice(e.target.value)} placeholder="Search by device..."
          style={{ padding: '8px 12px', border: '1px solid #d1d5db', borderRadius: 8, fontSize: 13, outline: 'none', width: 220 }} />
        <button onClick={handleSearch}
          style={{ padding: '8px 16px', background: '#3b82f6', color: '#fff', border: 'none', borderRadius: 8, fontSize: 13, fontWeight: 600, cursor: 'pointer' }}>
          Search
        </button>
      </div>

      <div style={{ background: '#fff', borderRadius: 10, boxShadow: '0 1px 3px rgba(0,0,0,0.08)', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
          <thead>
            <tr style={{ borderBottom: '1px solid #e2e8f0', background: '#f8fafc' }}>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Key</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Action</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Tier</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Client</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Device</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Expires</th>
              <th style={{ textAlign: 'left', padding: '12px 14px', color: '#64748b', fontWeight: 500 }}>Date</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr><td colSpan={7} style={{ padding: 20, textAlign: 'center', color: '#94a3b8' }}>Loading...</td></tr>
            ) : history.length === 0 ? (
              <tr><td colSpan={7} style={{ padding: 20, textAlign: 'center', color: '#94a3b8' }}>No history found</td></tr>
            ) : history.map(h => (
              <tr key={h.id} style={{ borderBottom: '1px solid #f1f5f9' }}>
                <td style={{ padding: '10px 14px', fontFamily: 'monospace', fontSize: 12 }}>{h.key}</td>
                <td style={{ padding: '10px 14px' }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                    background: h.action === 'trial' ? '#fef3c7' : h.action === 'activate' ? '#dcfce7' : '#dbeafe',
                    color: h.action === 'trial' ? '#92400e' : h.action === 'activate' ? '#166534' : '#1e40af',
                  }}>{h.action}</span>
                </td>
                <td style={{ padding: '10px 14px' }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                    background: h.tier === 'trial' ? '#fef3c7' : '#dbeafe',
                    color: h.tier === 'trial' ? '#92400e' : '#1e40af',
                  }}>{h.tier}</span>
                </td>
                <td style={{ padding: '10px 14px', color: '#334155' }}>{h.client_name || '-'}</td>
                <td style={{ padding: '10px 14px', fontFamily: 'monospace', fontSize: 11, color: '#64748b', maxWidth: 160, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{h.device_fingerprint}</td>
                <td style={{ padding: '10px 14px', color: '#64748b', fontSize: 12 }}>{h.expires_at}</td>
                <td style={{ padding: '10px 14px', color: '#64748b' }}>{h.created_at}</td>
              </tr>
            ))}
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
