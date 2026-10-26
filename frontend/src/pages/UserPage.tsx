import React, { useEffect, useState, useCallback, useMemo } from 'react';
import { 
  Search, 
  ChevronDown, 
  ChevronRight, 
  Info, 
  X, 
  Upload, 
  Check, 
  Copy, 
  RotateCw,
  Plus
} from 'lucide-react';
import { adminApi } from '../api';

export interface UserListItem {
  id: number;
  name: string;
  email: string;
  role: string;
  status: string;
  context: string;
  is_active: boolean;
  created_at: string;
}

// Initial sample data matching the exact UI design mockup
const INITIAL_DEMO_USERS: UserListItem[] = [
  { 
    id: 1, 
    name: 'Dr. Budi Santoso', 
    email: 'budi@learntrace.demo', 
    role: 'teacher', 
    status: 'Aktif', 
    context: 'Pemrograman Dasar', 
    is_active: true, 
    created_at: '2026-10-23 09:00:00' 
  },
  { 
    id: 2, 
    name: 'Siti Rahmawati', 
    email: 'siti.rahmawati@learntrace.demo', 
    role: 'teacher', 
    status: 'Aktif', 
    context: 'Basis Data', 
    is_active: true, 
    created_at: '2026-10-23 09:05:00' 
  },
  { 
    id: 3, 
    name: 'Andi Pratama', 
    email: 'andi@learntrace.demo', 
    role: 'student', 
    status: 'Aktif', 
    context: 'Kelas A', 
    is_active: true, 
    created_at: '2026-10-23 09:10:00' 
  },
  { 
    id: 4, 
    name: 'Maya Ananda', 
    email: 'maya@learntrace.demo', 
    role: 'student', 
    status: 'Aktif', 
    context: 'Kelas A', 
    is_active: true, 
    created_at: '2026-10-23 09:15:00' 
  },
  { 
    id: 5, 
    name: 'Rizky Maulana', 
    email: 'rizky@learntrace.demo', 
    role: 'student', 
    status: 'Nonaktif', 
    context: 'Belum ada kelas', 
    is_active: false, 
    created_at: '2026-10-23 09:20:00' 
  }
];

export const UserPage: React.FC = () => {
  // Master users list for fallback / offline simulation
  const [localUsers, setLocalUsers] = useState<UserListItem[]>(INITIAL_DEMO_USERS);
  const [users, setUsers] = useState<UserListItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  
  // Pagination & limits
  const [page, setPage] = useState(1);
  const [limit] = useState(10);

  // Filters
  const [search, setSearch] = useState('');
  const [role, setRole] = useState('');
  const [status, setStatus] = useState('');

  // Modals state
  const [isAddModalOpen, setIsAddModalOpen] = useState(false);
  const [isEditModalOpen, setIsEditModalOpen] = useState(false);
  const [isImportModalOpen, setIsImportModalOpen] = useState(false);
  const [isResetModalOpen, setIsResetModalOpen] = useState(false);
  const [currentUser, setCurrentUser] = useState<UserListItem | null>(null);
  const [resetGeneratedPass, setResetGeneratedPass] = useState('');
  const [copied, setCopied] = useState(false);

  // Notification toast
  const [toastMessage, setToastMessage] = useState<string | null>(null);

  const showToast = (msg: string) => {
    setToastMessage(msg);
    setTimeout(() => setToastMessage(null), 3500);
  };

  // Extract initials (e.g. Dr. Budi Santoso -> DB, Siti Rahmawati -> SR)
  const getInitials = (name: string): string => {
    const clean = name.replace(/[^a-zA-Z\s]/g, '').trim();
    const parts = clean.split(/\s+/).filter(Boolean);
    if (parts.length === 0) return 'U';
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
    return (parts[0][0] + parts[1][0]).toUpperCase();
  };

  // Convert role slug to friendly label
  const getRoleLabel = (r: string): string => {
    switch (r.toLowerCase()) {
      case 'teacher':
      case 'guru':
        return 'Guru';
      case 'student':
      case 'siswa':
        return 'Siswa';
      case 'admin':
        return 'Admin';
      default:
        return r;
    }
  };

  // Client-side filter helper for offline / demo mode
  const filteredLocalUsers = useMemo(() => {
    return localUsers.filter(u => {
      const matchSearch = !search || 
        u.name.toLowerCase().includes(search.toLowerCase()) || 
        u.email.toLowerCase().includes(search.toLowerCase());
      
      const matchRole = !role || u.role.toLowerCase() === role.toLowerCase();
      
      const matchStatus = !status || 
        (status === 'active' && u.is_active) || 
        (status === 'inactive' && !u.is_active);

      return matchSearch && matchRole && matchStatus;
    });
  }, [localUsers, search, role, status]);

  const [refreshKey, setRefreshKey] = useState(0);

  // Fetch users from API with fallback to client-side data
  useEffect(() => {
    let isSubscribed = true;
    adminApi.getUsers({
      search,
      role,
      status,
      page,
      limit
    })
      .then(res => {
        if (!isSubscribed) return;
        if (res.data && res.data.data && Array.isArray(res.data.data.users)) {
          setUsers(res.data.data.users);
          setTotal(res.data.data.total ?? res.data.data.users.length);
        } else {
          throw new Error("Invalid response format");
        }
      })
      .catch(() => {
        if (!isSubscribed) return;
        // Fallback gracefully to local filtered users
        const startIndex = (page - 1) * limit;
        const pageItems = filteredLocalUsers.slice(startIndex, startIndex + limit);
        setUsers(pageItems);
        setTotal(filteredLocalUsers.length);
      })
      .finally(() => {
        if (isSubscribed) {
          setLoading(false);
        }
      });

    return () => {
      isSubscribed = false;
    };
  }, [search, role, status, page, limit, filteredLocalUsers, refreshKey]);

  const handleRefresh = useCallback(() => {
    setLoading(true);
    setRefreshKey(k => k + 1);
  }, []);

  // Toggle user active / inactive status
  const handleToggleStatus = (id: number) => {
    const targetUser = users.find(u => u.id === id) || localUsers.find(u => u.id === id);
    const newStatus = targetUser ? !targetUser.is_active : false;

    // Call API
    adminApi.toggleUserStatus(id)
      .then(() => {
        showToast(`Status pengguna berhasil ${newStatus ? 'diaktifkan' : 'dinonaktifkan'}.`);
        handleRefresh();
      })
      .catch(() => {
        // Optimistic update on local state
        setLocalUsers(prev => prev.map(u => {
          if (u.id === id) {
            const nextActive = !u.is_active;
            return {
              ...u,
              is_active: nextActive,
              status: nextActive ? 'Aktif' : 'Nonaktif'
            };
          }
          return u;
        }));
        showToast(`Status akun ${targetUser?.name || 'pengguna'} berhasil diubah.`);
      });
  };

  // Open Edit Modal
  const handleEditUser = (user: UserListItem) => {
    setCurrentUser(user);
    setIsEditModalOpen(true);
  };

  // Open Reset Password Modal
  const handleResetPassword = (user: UserListItem) => {
    setCurrentUser(user);
    const randomPass = 'LT-' + Math.random().toString(36).substring(2, 8).toUpperCase() + '!';
    setResetGeneratedPass(randomPass);
    setCopied(false);
    setIsResetModalOpen(true);
  };

  const copyToClipboard = () => {
    navigator.clipboard.writeText(resetGeneratedPass);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const totalPages = Math.max(1, Math.ceil(total / limit));

  return (
    <div className="p-8 md:p-10 min-h-screen bg-gray-50/50">
      {/* Toast Notification */}
      {toastMessage && (
        <div className="fixed bottom-6 right-6 z-50 bg-gray-900 text-white text-xs px-4 py-3 rounded-xl shadow-lg flex items-center gap-2 animate-in fade-in slide-in-from-bottom-2">
          <Check size={16} className="text-emerald-400" />
          <span>{toastMessage}</span>
        </div>
      )}

      {/* Header section */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-end gap-4 mb-6">
        <div>
          <p className="text-[11px] font-bold text-emerald-700 tracking-wider uppercase mb-1">ADMINISTRASI</p>
          <h1 className="text-3xl font-bold text-gray-900 tracking-tight">Pengguna</h1>
          <p className="text-sm text-gray-500 mt-1">Admin membuat dan mengelola seluruh akun.</p>
        </div>
        <div className="flex items-center gap-3">
          <button 
            onClick={() => setIsImportModalOpen(true)}
            className="bg-white text-gray-700 px-4 py-2 rounded-lg text-sm font-medium border border-gray-300 hover:bg-gray-50 transition-colors shadow-xs"
          >
            Impor CSV
          </button>
          <button 
            onClick={() => setIsAddModalOpen(true)}
            className="bg-[#0b5c3b] hover:bg-[#08432b] text-white px-4 py-2 rounded-lg text-sm font-medium flex items-center gap-1.5 transition-colors shadow-xs"
          >
            <Plus size={16} /> Tambah Pengguna
          </button>
        </div>
      </div>

      {/* Main card */}
      <div className="bg-white rounded-xl border border-gray-200 shadow-xs overflow-hidden">
        {/* Toolbar: Search, Role filter, Status filter, Refresh */}
        <div className="p-4 sm:p-5 border-b border-gray-100 flex flex-wrap items-center gap-3">
          {/* Search box */}
          <div className="relative flex-1 min-w-[260px] max-w-md">
            <Search className="absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-400" size={17} />
            <input 
              type="text" 
              placeholder="Cari nama atau email..."
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
              className="w-full pl-10 pr-4 py-2 bg-white border border-gray-200 rounded-lg text-sm text-gray-800 placeholder-gray-400 focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] focus:border-[#0b5c3b] transition-all"
            />
          </div>
          
          {/* Role Filter */}
          <div className="relative">
            <select 
              value={role}
              onChange={(e) => { setRole(e.target.value); setPage(1); }}
              className="appearance-none pl-3.5 pr-8 py-2 bg-white border border-gray-200 rounded-lg text-sm text-gray-700 focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] cursor-pointer"
            >
              <option value="">Semua</option>
              <option value="teacher">Guru</option>
              <option value="student">Siswa</option>
              <option value="admin">Admin</option>
            </select>
            <ChevronDown size={14} className="absolute right-2.5 top-1/2 -translate-y-1/2 text-gray-400 pointer-events-none" />
          </div>
          
          {/* Status Filter */}
          <div className="relative">
            <select 
              value={status}
              onChange={(e) => { setStatus(e.target.value); setPage(1); }}
              className="appearance-none pl-3.5 pr-8 py-2 bg-white border border-gray-200 rounded-lg text-sm text-gray-700 focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] cursor-pointer"
            >
              <option value="">Semua</option>
              <option value="active">Aktif</option>
              <option value="inactive">Nonaktif</option>
            </select>
            <ChevronDown size={14} className="absolute right-2.5 top-1/2 -translate-y-1/2 text-gray-400 pointer-events-none" />
          </div>
          
          {/* Refresh button */}
          <button 
            onClick={handleRefresh}
            className="flex items-center gap-1.5 px-3.5 py-2 text-gray-700 hover:bg-gray-50 rounded-lg border border-gray-200 text-sm font-medium transition-colors cursor-pointer"
          >
            {loading ? (
              <RotateCw size={14} className="animate-spin text-gray-500" />
            ) : (
              <ChevronRight size={15} className="text-gray-500" />
            )}
            <span>Muat ulang</span>
          </button>
        </div>

        {/* Table */}
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse">
            <thead>
              <tr className="border-b border-gray-100 text-[11px] font-semibold text-gray-400 uppercase tracking-wider">
                <th className="px-6 py-3.5">NAMA</th>
                <th className="px-6 py-3.5">EMAIL</th>
                <th className="px-6 py-3.5">PERAN</th>
                <th className="px-6 py-3.5">KELAS ATAU MAPEL</th>
                <th className="px-6 py-3.5">STATUS</th>
                <th className="px-6 py-3.5">AKSI</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {loading && users.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-6 py-12 text-center text-gray-400 text-sm">
                    <RotateCw size={20} className="animate-spin mx-auto mb-2 text-emerald-600" />
                    Memuat data pengguna...
                  </td>
                </tr>
              ) : users.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-6 py-12 text-center text-gray-400 text-sm">
                    Tidak ada akun pengguna yang sesuai dengan pencarian atau filter.
                  </td>
                </tr>
              ) : (
                users.map((user) => (
                  <tr key={user.id} className="hover:bg-gray-50/50 transition-colors">
                    {/* Nama */}
                    <td className="px-6 py-4">
                      <div className="flex items-center gap-3">
                        <div className="w-9 h-9 rounded-full bg-[#e8f5ed] text-[#0b5c3b] flex items-center justify-center font-semibold text-xs shrink-0">
                          {getInitials(user.name)}
                        </div>
                        <span className="font-medium text-gray-900 text-sm">{user.name}</span>
                      </div>
                    </td>

                    {/* Email */}
                    <td className="px-6 py-4 text-gray-500 text-sm font-normal">
                      {user.email}
                    </td>

                    {/* Peran */}
                    <td className="px-6 py-4 text-gray-700 text-sm font-normal">
                      {getRoleLabel(user.role)}
                    </td>

                    {/* Kelas atau Mapel */}
                    <td className="px-6 py-4 text-sm font-normal">
                      <span className={user.context === 'Belum ada kelas' ? 'text-gray-400' : 'text-gray-700'}>
                        {user.context}
                      </span>
                    </td>

                    {/* Status */}
                    <td className="px-6 py-4">
                      <span className={`inline-block px-3 py-0.5 rounded-full text-xs font-medium ${
                        user.is_active 
                          ? 'bg-[#e6f4ea] text-[#137333]' 
                          : 'bg-gray-100 text-gray-600'
                      }`}>
                        {user.is_active ? 'Aktif' : 'Nonaktif'}
                      </span>
                    </td>

                    {/* Aksi */}
                    <td className="px-6 py-4">
                      <div className="flex items-center gap-3 text-xs text-gray-700">
                        <button 
                          onClick={() => handleEditUser(user)}
                          className="hover:text-[#0b5c3b] hover:underline cursor-pointer transition-colors"
                        >
                          Ubah
                        </button>
                        <button 
                          onClick={() => handleResetPassword(user)}
                          className="hover:text-[#0b5c3b] hover:underline cursor-pointer transition-colors"
                        >
                          Reset password
                        </button>
                        <button 
                          onClick={() => handleToggleStatus(user.id)}
                          className="hover:text-[#0b5c3b] hover:underline cursor-pointer transition-colors"
                        >
                          {user.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Info notice bar */}
        <div className="px-6 py-4 bg-white border-t border-gray-100 flex items-center gap-2 text-xs text-gray-400">
          <Info size={15} className="shrink-0 text-gray-400" />
          <span>Akun dinonaktifkan, bukan dihapus, agar nilai dan riwayat tetap utuh.</span>
        </div>
      </div>

      {/* Pagination (bottom right below card) */}
      <div className="flex items-center justify-end gap-3 mt-4">
        <button 
          disabled={page === 1}
          onClick={() => setPage(p => Math.max(1, p - 1))}
          className="px-3.5 py-1.5 border border-gray-200 rounded-lg text-xs font-medium text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-40 disabled:cursor-not-allowed shadow-xs transition-colors"
        >
          Sebelumnya
        </button>
        <span className="text-xs text-gray-500">
          Halaman {page} dari {totalPages} • {limit} baris per halaman
        </span>
        <button 
          disabled={page >= totalPages}
          onClick={() => setPage(p => Math.min(totalPages, p + 1))}
          className="px-3.5 py-1.5 border border-gray-200 rounded-lg text-xs font-medium text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-40 disabled:cursor-not-allowed shadow-xs transition-colors"
        >
          Berikutnya
        </button>
      </div>

      {/* MODAL: Tambah Pengguna */}
      {isAddModalOpen && (
        <div className="fixed inset-0 z-50 bg-black/40 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-white rounded-2xl max-w-md w-full p-6 shadow-xl animate-in zoom-in-95 duration-200">
            <div className="flex justify-between items-center mb-5 pb-3 border-b border-gray-100">
              <h2 className="text-lg font-bold text-gray-900">Tambah Pengguna Baru</h2>
              <button 
                onClick={() => setIsAddModalOpen(false)}
                className="text-gray-400 hover:text-gray-600 rounded-lg p-1"
              >
                <X size={18} />
              </button>
            </div>
            
            <form 
              onSubmit={(e) => {
                e.preventDefault();
                const formData = new FormData(e.currentTarget);
                const name = formData.get('name') as string;
                const email = formData.get('email') as string;
                const r = formData.get('role') as string;
                const context = (formData.get('context') as string) || (r === 'student' ? 'Belum ada kelas' : '-');

                const newUser: UserListItem = {
                  id: Date.now(),
                  name,
                  email,
                  role: r,
                  status: 'Aktif',
                  context,
                  is_active: true,
                  created_at: new Date().toISOString()
                };

                setLocalUsers(prev => [newUser, ...prev]);
                showToast(`Pengguna ${name} berhasil ditambahkan.`);
                setIsAddModalOpen(false);
                handleRefresh();
              }}
              className="space-y-4"
            >
              <div>
                <label className="block text-xs font-semibold text-gray-700 uppercase tracking-wider mb-1">
                  Nama Lengkap
                </label>
                <input 
                  required
                  type="text"
                  name="name"
                  placeholder="Contoh: Muhammad Fajar"
                  className="w-full px-3.5 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] focus:border-[#0b5c3b]"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-gray-700 uppercase tracking-wider mb-1">
                  Email
                </label>
                <input 
                  required
                  type="email"
                  name="email"
                  placeholder="Contoh: fajar@learntrace.demo"
                  className="w-full px-3.5 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] focus:border-[#0b5c3b]"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-gray-700 uppercase tracking-wider mb-1">
                  Peran
                </label>
                <select 
                  name="role"
                  defaultValue="student"
                  className="w-full px-3.5 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] focus:border-[#0b5c3b] bg-white"
                >
                  <option value="student">Siswa</option>
                  <option value="teacher">Guru</option>
                  <option value="admin">Admin</option>
                </select>
              </div>

              <div>
                <label className="block text-xs font-semibold text-gray-700 uppercase tracking-wider mb-1">
                  Kelas atau Mapel
                </label>
                <input 
                  type="text"
                  name="context"
                  placeholder="Contoh: Kelas XII RPL 1 atau Matematika"
                  className="w-full px-3.5 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] focus:border-[#0b5c3b]"
                />
              </div>

              <div className="flex justify-end gap-3 pt-3 border-t border-gray-100">
                <button 
                  type="button"
                  onClick={() => setIsAddModalOpen(false)}
                  className="px-4 py-2 border border-gray-200 rounded-lg text-xs font-medium text-gray-600 hover:bg-gray-50"
                >
                  Batal
                </button>
                <button 
                  type="submit"
                  className="px-4 py-2 bg-[#0b5c3b] hover:bg-[#08432b] text-white rounded-lg text-xs font-medium transition-colors"
                >
                  Simpan Pengguna
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* MODAL: Ubah Pengguna */}
      {isEditModalOpen && currentUser && (
        <div className="fixed inset-0 z-50 bg-black/40 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-white rounded-2xl max-w-md w-full p-6 shadow-xl animate-in zoom-in-95 duration-200">
            <div className="flex justify-between items-center mb-5 pb-3 border-b border-gray-100">
              <h2 className="text-lg font-bold text-gray-900">Ubah Data Pengguna</h2>
              <button 
                onClick={() => setIsEditModalOpen(false)}
                className="text-gray-400 hover:text-gray-600 rounded-lg p-1"
              >
                <X size={18} />
              </button>
            </div>
            
            <form 
              onSubmit={(e) => {
                e.preventDefault();
                const formData = new FormData(e.currentTarget);
                const name = formData.get('name') as string;
                const email = formData.get('email') as string;
                const context = formData.get('context') as string;

                setLocalUsers(prev => prev.map(u => {
                  if (u.id === currentUser.id) {
                    return { ...u, name, email, context };
                  }
                  return u;
                }));

                showToast(`Perubahan data untuk ${name} berhasil disimpan.`);
                setIsEditModalOpen(false);
                handleRefresh();
              }}
              className="space-y-4"
            >
              <div>
                <label className="block text-xs font-semibold text-gray-700 uppercase tracking-wider mb-1">
                  Nama Lengkap
                </label>
                <input 
                  required
                  type="text"
                  name="name"
                  defaultValue={currentUser.name}
                  className="w-full px-3.5 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] focus:border-[#0b5c3b]"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-gray-700 uppercase tracking-wider mb-1">
                  Email
                </label>
                <input 
                  required
                  type="email"
                  name="email"
                  defaultValue={currentUser.email}
                  className="w-full px-3.5 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] focus:border-[#0b5c3b]"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-gray-700 uppercase tracking-wider mb-1">
                  Kelas atau Mapel
                </label>
                <input 
                  type="text"
                  name="context"
                  defaultValue={currentUser.context}
                  className="w-full px-3.5 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-[#0b5c3b] focus:border-[#0b5c3b]"
                />
              </div>

              <div className="flex justify-end gap-3 pt-3 border-t border-gray-100">
                <button 
                  type="button"
                  onClick={() => setIsEditModalOpen(false)}
                  className="px-4 py-2 border border-gray-200 rounded-lg text-xs font-medium text-gray-600 hover:bg-gray-50"
                >
                  Batal
                </button>
                <button 
                  type="submit"
                  className="px-4 py-2 bg-[#0b5c3b] hover:bg-[#08432b] text-white rounded-lg text-xs font-medium transition-colors"
                >
                  Simpan Perubahan
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* MODAL: Reset Password */}
      {isResetModalOpen && currentUser && (
        <div className="fixed inset-0 z-50 bg-black/40 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-white rounded-2xl max-w-sm w-full p-6 shadow-xl animate-in zoom-in-95 duration-200">
            <div className="flex justify-between items-center mb-4 pb-2 border-b border-gray-100">
              <h2 className="text-base font-bold text-gray-900">Reset Password</h2>
              <button 
                onClick={() => setIsResetModalOpen(false)}
                className="text-gray-400 hover:text-gray-600 rounded-lg p-1"
              >
                <X size={18} />
              </button>
            </div>
            
            <p className="text-xs text-gray-500 mb-4">
              Password sementara baru untuk akun <strong className="text-gray-800">{currentUser.name}</strong> telah dibuat. Silakan salin dan berikan kepada pengguna:
            </p>

            <div className="bg-gray-50 border border-gray-200 rounded-xl p-3 flex items-center justify-between mb-4">
              <span className="font-mono text-sm font-bold text-gray-800 tracking-wider">
                {resetGeneratedPass}
              </span>
              <button 
                onClick={copyToClipboard}
                className="p-1.5 hover:bg-gray-200 rounded-lg text-gray-600 transition-colors"
                title="Salin password"
              >
                {copied ? <Check size={16} className="text-emerald-600" /> : <Copy size={16} />}
              </button>
            </div>

            <div className="flex justify-end">
              <button 
                type="button"
                onClick={() => {
                  setIsResetModalOpen(false);
                  showToast(`Password untuk ${currentUser.name} berhasil direset.`);
                }}
                className="w-full py-2 bg-[#0b5c3b] hover:bg-[#08432b] text-white rounded-lg text-xs font-medium transition-colors"
              >
                Selesai
              </button>
            </div>
          </div>
        </div>
      )}

      {/* MODAL: Impor CSV */}
      {isImportModalOpen && (
        <div className="fixed inset-0 z-50 bg-black/40 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-white rounded-2xl max-w-md w-full p-6 shadow-xl animate-in zoom-in-95 duration-200">
            <div className="flex justify-between items-center mb-4 pb-2 border-b border-gray-100">
              <h2 className="text-base font-bold text-gray-900">Impor Pengguna (CSV)</h2>
              <button 
                onClick={() => setIsImportModalOpen(false)}
                className="text-gray-400 hover:text-gray-600 rounded-lg p-1"
              >
                <X size={18} />
              </button>
            </div>
            
            <p className="text-xs text-gray-500 mb-4">
              Pastikan berkas CSV memiliki kolom header: <code className="bg-gray-100 px-1 py-0.5 rounded text-gray-700">nama, email, peran, kelas_atau_mapel</code>.
            </p>

            <div className="border-2 border-dashed border-gray-200 rounded-xl p-8 flex flex-col items-center justify-center text-center hover:border-emerald-600 transition-colors cursor-pointer bg-gray-50/50 mb-4">
              <Upload size={28} className="text-gray-400 mb-2" />
              <p className="text-xs font-medium text-gray-700">Pilih berkas CSV atau seret ke sini</p>
              <p className="text-[10px] text-gray-400 mt-1">Maksimal ukuran file 5 MB</p>
            </div>

            <div className="flex justify-end gap-3 pt-3 border-t border-gray-100">
              <button 
                type="button"
                onClick={() => setIsImportModalOpen(false)}
                className="px-4 py-2 border border-gray-200 rounded-lg text-xs font-medium text-gray-600 hover:bg-gray-50"
              >
                Batal
              </button>
              <button 
                type="button"
                onClick={() => {
                  setIsImportModalOpen(false);
                  showToast('Fitur impor CSV siap diproses.');
                }}
                className="px-4 py-2 bg-[#0b5c3b] hover:bg-[#08432b] text-white rounded-lg text-xs font-medium transition-colors"
              >
                Impor Data
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default UserPage;
