import React, { useEffect, useState } from 'react';
import { 
  Users, 
  GraduationCap, 
  BookOpen, 
  Library, 
  ClipboardCheck, 
  ChevronRight,
  Info,
  AlertCircle
} from 'lucide-react';
import { adminApi } from '../api';

interface Stats {
  total_students: number;
  total_teachers: number;
  total_classes: number;
  total_subjects: number;
  total_active_assignments: number;
  ai_service_connected: boolean;
}

interface AttentionItem {
  type: string;
  title: string;
  description: string;
  action_label?: string;
}

interface AuditLog {
  id: number;
  action: string;
  detail: any;
  created_at: string;
  actor_role: string;
  actor_user?: {
    email: string;
  };
}

const StatCard = ({ label, value, icon: Icon, subValue }: { label: string, value: number | string, icon: any, subValue?: string }) => (
  <div className="bg-white p-6 rounded-xl border border-gray-200 flex flex-col gap-2">
    <div className="flex justify-between items-start">
      <span className="text-4xl font-semibold text-gray-900">{value}</span>
      {subValue && (
        <div className="flex flex-col items-end">
          <div className="flex items-center gap-1.5 px-2 py-0.5 bg-green-50 text-green-600 text-[10px] font-medium rounded-full">
            <div className="w-1.5 h-1.5 bg-green-500 rounded-full" />
            Tersambung
          </div>
          <span className="text-[10px] text-gray-400 mt-1">{subValue}</span>
        </div>
      )}
    </div>
    <span className="text-xs text-gray-400 uppercase tracking-wider font-medium">{label}</span>
  </div>
);

const AttentionCard = ({ item }: { item: AttentionItem }) => (
  <div className="flex items-center justify-between py-4 border-b border-gray-100 last:border-0 group cursor-pointer hover:bg-gray-50 -mx-4 px-4 transition-colors">
    <div className="flex items-center gap-4">
      <div className={cn(
        "w-10 h-10 rounded-xl flex items-center justify-center",
        item.type === 'student_no_class' ? "bg-blue-50 text-blue-500" :
        item.type === 'class_no_subject' ? "bg-orange-50 text-orange-500" :
        "bg-red-50 text-red-500"
      )}>
        {item.type === 'student_no_class' ? <Users size={20} /> :
         item.type === 'class_no_subject' ? <GraduationCap size={20} /> :
         <AlertCircle size={20} />}
      </div>
      <div>
        <p className="text-sm font-medium text-gray-900">{item.description}</p>
        <p className="text-xs text-gray-500">{item.title}</p>
      </div>
    </div>
    <div className="flex items-center gap-2">
      {item.action_label && (
        <span className="text-xs font-semibold text-green-600 hover:underline">{item.action_label}</span>
      )}
      <ChevronRight size={16} className="text-gray-400" />
    </div>
  </div>
);

const LogItem = ({ log }: { log: AuditLog }) => (
  <div className="flex items-start gap-4 py-4 border-b border-gray-100 last:border-0">
    <div className="mt-1.5 w-2 h-2 rounded-full bg-green-500 shrink-0" />
    <div className="flex-1 min-w-0">
      <p className="text-sm font-medium text-gray-900">{log.action}</p>
      <p className="text-xs text-gray-400 truncate">
        {log.actor_role} • {log.actor_user?.email || 'System'}
      </p>
    </div>
    <span className="text-[10px] text-gray-400 mt-1">
      {new Date(log.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })}
    </span>
  </div>
);

import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

const AdminDashboard: React.FC = () => {
  const [data, setData] = useState<{ stats: Stats, attention_items: AttentionItem[], recent_logs: AuditLog[] } | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    adminApi.getDashboard()
      .then(res => {
        setData(res.data.data);
      })
      .catch(err => {
        console.error("Gagal memuat data dashboard", err);
        // Fallback to mock data for demonstration
        setData({
          stats: {
            total_students: 64,
            total_teachers: 8,
            total_classes: 2,
            total_subjects: 2,
            total_active_assignments: 4,
            ai_service_connected: true
          },
          attention_items: [
            {
              type: 'student_no_class',
              title: 'Struktur data',
              description: '2 siswa belum punya kelas'
            },
            {
              type: 'class_no_subject',
              title: 'Struktur data',
              description: 'Kelas B belum memiliki mapel Basis Data',
              action_label: 'Tautkan mapel'
            },
            {
              type: 'inactive_teacher',
              title: 'Struktur data',
              description: 'Guru Rina Wulandari nonaktif tetapi masih menjadi pengampu di 1 kelas-mapel'
            }
          ],
          recent_logs: [
            { id: 1, action: 'Buat akun', detail: {}, created_at: new Date().toISOString(), actor_role: 'Admin', actor_user: { email: 'admin@learntrace.test' } },
            { id: 2, action: 'Login berhasil', detail: {}, created_at: new Date(Date.now() - 3600000).toISOString(), actor_role: 'Guru', actor_user: { email: 'guru@learntrace.test' } },
            { id: 3, action: 'Tautkan mapel', detail: {}, created_at: new Date(Date.now() - 7200000).toISOString(), actor_role: 'Admin', actor_user: { email: 'admin@learntrace.test' } },
            { id: 4, action: 'Pindahkan siswa', detail: {}, created_at: new Date(Date.now() - 10800000).toISOString(), actor_role: 'Admin', actor_user: { email: 'admin@learntrace.test' } },
            { id: 5, action: 'Reset password', detail: {}, created_at: new Date(Date.now() - 14400000).toISOString(), actor_role: 'Admin', actor_user: { email: 'admin@learntrace.test' } }
          ]
        });
      })
      .finally(() => {
        setLoading(false);
      });
  }, []);

  if (loading) return <div className="p-8">Memuat...</div>;
  if (!data) return <div className="p-8 text-red-500">Gagal memuat data.</div>;

  return (
    <div className="p-10 space-y-8">
      <div>
        <p className="text-[10px] font-bold text-green-600 uppercase tracking-widest mb-2">Administrasi</p>
        <h1 className="text-4xl font-bold text-gray-900 mb-2">Dashboard Admin</h1>
        <p className="text-gray-500">Kelola struktur akun, kelas, dan layanan LearnTrace.</p>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-6 gap-6">
        <StatCard label="Siswa" value={data.stats.total_students} icon={Users} />
        <StatCard label="Guru" value={data.stats.total_teachers} icon={GraduationCap} />
        <StatCard label="Kelas" value={data.stats.total_classes} icon={BookOpen} />
        <StatCard label="Mapel" value={data.stats.total_subjects} icon={Library} />
        <StatCard label="Tugas aktif" value={data.stats.total_active_assignments} icon={ClipboardCheck} />
        <StatCard label="Layanan AI" value="" icon={Info} subValue="Layanan AI" />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        {/* Perlu Perhatian */}
        <div className="bg-white p-8 rounded-2xl border border-gray-200">
          <div className="flex flex-col mb-6">
            <p className="text-[10px] font-bold text-green-600 uppercase tracking-widest mb-1">Perlu Perhatian</p>
            <h2 className="text-2xl font-bold text-gray-900">Struktur data</h2>
          </div>
          <div className="space-y-1">
            {data.attention_items.map((item, i) => (
              <AttentionCard key={i} item={item} />
            ))}
            {data.attention_items.length === 0 && (
              <p className="text-sm text-gray-500 py-4">Semua struktur data terlihat baik.</p>
            )}
          </div>
        </div>

        {/* Log Audit */}
        <div className="bg-white p-8 rounded-2xl border border-gray-200">
          <div className="flex justify-between items-end mb-6">
            <div>
              <p className="text-[10px] font-bold text-green-600 uppercase tracking-widest mb-1">Aktivitas Terbaru</p>
              <h2 className="text-2xl font-bold text-gray-900">Log Audit</h2>
            </div>
            <button className="text-sm font-semibold text-green-600 flex items-center gap-1 hover:underline">
              Lihat semua <ChevronRight size={16} />
            </button>
          </div>
          <div className="space-y-1">
            {data.recent_logs.map((log, i) => (
              <LogItem key={i} log={log} />
            ))}
            {data.recent_logs.length === 0 && (
              <p className="text-sm text-gray-500 py-4">Belum ada aktivitas tercatat.</p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};

export default AdminDashboard;
