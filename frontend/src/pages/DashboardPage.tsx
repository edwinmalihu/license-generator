import { useEffect, useState } from 'react';
import { useAuth } from '../lib/auth';
import { api } from '../lib/api';
import { Key, Activity, Clock, AlertTriangle } from 'lucide-react';

interface DashboardData {
  total_keys: number;
  active_keys: number;
  trial_keys: number;
  expired_keys: number;
  used_keys: number;
  unused_keys: number;
  recent_activations: {
    id: number;
    key: string;
    tier: string;
    client_name: string | null;
    device_fingerprint: string;
    action: string;
    expires_at: string;
    created_at: string;
  }[];
}

export default function DashboardPage() {
  const { token } = useAuth();
  const [data, setData] = useState<DashboardData | undefined>(undefined);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api<{ data: DashboardData }>('/api/admin/dashboard', { token })
      .then(res => setData(res.data))
      .finally(() => setLoading(false));
  }, [token]);

  if (loading) return <p style={{ color: '#64748b' }}>Loading...</p>;
  if (!data) return <p style={{ color: '#dc2626' }}>Failed to load dashboard</p>;

  const stats = [
    { label: 'Total Keys', value: data.total_keys, icon: Key, color: '#3b82f6', bg: '#eff6ff' },
    { label: 'Active', value: data.active_keys, icon: Activity, color: '#16a34a', bg: '#f0fdf4' },
    { label: 'Trial', value: data.trial_keys, icon: Clock, color: '#d97706', bg: '#fffbeb' },
    { label: 'Expired', value: data.expired_keys, icon: AlertTriangle, color: '#dc2626', bg: '#fef2f2' },
  ];

  return (
    <div>
      <h1 style={{ fontSize: 24, fontWeight: 700, color: '#0f172a', marginBottom: 24 }}>Dashboard</h1>

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 16, marginBottom: 32 }}>
        {stats.map(s => (
          <div key={s.label} style={{
            background: '#fff', borderRadius: 10, padding: '20px 16px',
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)', display: 'flex', alignItems: 'center', gap: 14,
          }}>
            <div style={{ width: 44, height: 44, borderRadius: 10, background: s.bg, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
              <s.icon size={20} color={s.color} />
            </div>
            <div>
              <div style={{ fontSize: 12, color: '#64748b' }}>{s.label}</div>
              <div style={{ fontSize: 24, fontWeight: 700, color: '#0f172a' }}>{s.value}</div>
            </div>
          </div>
        ))}
      </div>

      <div style={{ background: '#fff', borderRadius: 10, padding: 20, boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
        <h2 style={{ fontSize: 16, fontWeight: 600, color: '#0f172a', marginBottom: 16 }}>Recent Activations</h2>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
          <thead>
            <tr style={{ borderBottom: '1px solid #e2e8f0' }}>
              <th style={{ textAlign: 'left', padding: '10px 12px', color: '#64748b', fontWeight: 500 }}>Key</th>
              <th style={{ textAlign: 'left', padding: '10px 12px', color: '#64748b', fontWeight: 500 }}>Client</th>
              <th style={{ textAlign: 'left', padding: '10px 12px', color: '#64748b', fontWeight: 500 }}>Action</th>
              <th style={{ textAlign: 'left', padding: '10px 12px', color: '#64748b', fontWeight: 500 }}>Tier</th>
              <th style={{ textAlign: 'left', padding: '10px 12px', color: '#64748b', fontWeight: 500 }}>Date</th>
            </tr>
          </thead>
          <tbody>
            {(data.recent_activations ?? []).map(a => (
              <tr key={a.id} style={{ borderBottom: '1px solid #f1f5f9' }}>
                <td style={{ padding: '10px 12px', fontFamily: 'monospace', fontSize: 12 }}>{a.key}</td>
                <td style={{ padding: '10px 12px', color: '#334155' }}>{a.client_name || '-'}</td>
                <td style={{ padding: '10px 12px' }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                    background: a.action === 'trial' ? '#fef3c7' : '#dcfce7',
                    color: a.action === 'trial' ? '#92400e' : '#166534',
                  }}>{a.action}</span>
                </td>
                <td style={{ padding: '10px 12px' }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                    background: a.tier === 'trial' ? '#fef3c7' : '#dbeafe',
                    color: a.tier === 'trial' ? '#92400e' : '#1e40af',
                  }}>{a.tier}</span>
                </td>
                <td style={{ padding: '10px 12px', color: '#64748b' }}>{a.created_at}</td>
              </tr>
            ))}
            {(data.recent_activations ?? []).length === 0 && (
              <tr><td colSpan={5} style={{ padding: '20px 12px', textAlign: 'center', color: '#94a3b8' }}>No activations yet</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
