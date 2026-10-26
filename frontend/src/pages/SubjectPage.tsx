import React, { useEffect, useState } from 'react';
import { 
  Search, 
  RotateCw, 
  Plus, 
  PencilLine, 
  Trash2, 
  AlertCircle,
  X
} from 'lucide-react';
import { adminApi } from '../api';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

interface Subject {
  id: number;
  name: string;
  teacher_count: number;
  class_count: number;
  teacher_name: string;
  can_delete: boolean;
}

const SubjectPage: React.FC = () => {
  const [subjects, setSubjects] = useState<Subject[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [search, setSearch] = useState('');
  
  // Modal state
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [currentSubject, setCurrentSubject] = useState<{id?: number, name: string} | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const fetchSubjects = () => {
    setLoading(true);
    adminApi.getSubjects()
      .then(res => {
        setSubjects(res.data.data);
        setError(null);
      })
      .catch(err => {
        console.error(err);
        setError("Gagal memuat data mapel.");
        // Mock data for demo
        setSubjects([
          { id: 1, name: 'Pemrograman Dasar', teacher_count: 2, class_count: 2, teacher_name: '2 guru', can_delete: false },
          { id: 2, name: 'Basis Data', teacher_count: 1, class_count: 1, teacher_name: 'Siti Rahmawati', can_delete: false }
        ]);
      })
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    fetchSubjects();
  }, []);

  const handleOpenModal = (subject?: Subject) => {
    setCurrentSubject(subject ? { id: subject.id, name: subject.name } : { name: '' });
    setIsModalOpen(true);
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!currentSubject?.name) return;

    setSubmitting(true);
    const promise = currentSubject.id 
      ? adminApi.updateSubject(currentSubject.id, currentSubject.name)
      : adminApi.createSubject(currentSubject.name);

    promise
      .then(() => {
        setIsModalOpen(false);
        fetchSubjects();
      })
      .catch(err => {
        console.error(err);
        alert("Gagal menyimpan data.");
      })
      .finally(() => setSubmitting(false));
  };

  const handleDelete = (id: number) => {
    if (!window.confirm("Apakah Anda yakin ingin menghapus mapel ini?")) return;
    
    adminApi.deleteSubject(id)
      .then(() => fetchSubjects())
      .catch(err => {
        console.error(err);
        alert("Gagal menghapus data.");
      });
  };

  const filteredSubjects = subjects.filter(s => 
    s.name.toLowerCase().includes(search.toLowerCase())
  );

  return (
    <div className="p-10 space-y-8">
      <div className="flex justify-between items-end">
        <div>
          <p className="text-[10px] font-bold text-green-600 uppercase tracking-widest mb-2">Administrasi</p>
          <h1 className="text-4xl font-bold text-gray-900 mb-2">Mapel</h1>
          <p className="text-gray-500">Setiap guru memegang tepat satu mapel.</p>
        </div>
        <button 
          onClick={() => handleOpenModal()}
          className="bg-primary text-white px-6 py-3 rounded-xl font-bold flex items-center gap-2 hover:bg-primary-light transition-colors"
        >
          <Plus size={20} /> Tambah Mapel
        </button>
      </div>

      <div className="bg-white rounded-2xl border border-gray-200 overflow-hidden shadow-sm">
        {/* Toolbar */}
        <div className="p-6 border-b border-gray-100 flex justify-between items-center gap-4">
          <div className="relative flex-1 max-w-md">
            <Search className="absolute left-4 top-1/2 -translate-y-1/2 text-gray-400" size={18} />
            <input 
              type="text" 
              placeholder="Cari mapel..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="w-full pl-11 pr-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all text-sm"
            />
          </div>
          <button 
            onClick={fetchSubjects}
            className="flex items-center gap-2 px-4 py-2.5 text-gray-600 hover:bg-gray-50 rounded-xl border border-gray-200 text-sm font-medium transition-colors"
          >
            <RotateCw size={16} className={loading ? "animate-spin" : ""} />
            Muat ulang
          </button>
        </div>

        {/* Table */}
        <div className="overflow-x-auto">
          <table className="w-full text-left">
            <thead>
              <tr className="bg-gray-50/50 text-[10px] font-bold text-gray-400 uppercase tracking-wider">
                <th className="px-6 py-4">Nama Mapel</th>
                <th className="px-6 py-4">Guru</th>
                <th className="px-6 py-4">Jumlah Guru</th>
                <th className="px-6 py-4">Jumlah Kelas</th>
                <th className="px-6 py-4">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {loading ? (
                <tr>
                  <td colSpan={5} className="px-6 py-12 text-center text-gray-500 text-sm">Memuat data...</td>
                </tr>
              ) : error ? (
                <tr>
                  <td colSpan={5} className="px-6 py-12 text-center text-red-500 text-sm">{error}</td>
                </tr>
              ) : filteredSubjects.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-6 py-12 text-center text-gray-500 text-sm">Tidak ada data mapel.</td>
                </tr>
              ) : (
                filteredSubjects.map((subject) => (
                  <tr key={subject.id} className="hover:bg-gray-50/50 transition-colors">
                    <td className="px-6 py-4 font-bold text-gray-900 text-sm">{subject.name}</td>
                    <td className="px-6 py-4 text-gray-500 text-sm">{subject.teacher_name}</td>
                    <td className="px-6 py-4 text-gray-500 text-sm">{subject.teacher_count} guru</td>
                    <td className="px-6 py-4 text-gray-500 text-sm">{subject.class_count} kelas</td>
                    <td className="px-6 py-4">
                      <div className="flex items-center gap-3">
                        <button 
                          onClick={() => handleOpenModal(subject)}
                          className="text-primary font-bold text-xs hover:underline flex items-center gap-1"
                        >
                          Ubah
                        </button>
                        <div className="relative group">
                          <button 
                            disabled={!subject.can_delete}
                            onClick={() => handleDelete(subject.id)}
                            className={cn(
                              "font-bold text-xs flex items-center gap-1",
                              subject.can_delete ? "text-red-500 hover:underline" : "text-gray-300 cursor-not-allowed"
                            )}
                          >
                            Hapus
                          </button>
                          {!subject.can_delete && (
                            <div className="absolute bottom-full left-1/2 -translate-x-1/2 mb-2 hidden group-hover:block w-48 p-2 bg-gray-900 text-white text-[10px] rounded shadow-lg z-10 text-center">
                              Mapel yang masih digunakan kelas tidak dapat dihapus.
                              <div className="absolute top-full left-1/2 -translate-x-1/2 border-8 border-transparent border-t-gray-900" />
                            </div>
                          )}
                        </div>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        
        {/* Footer info */}
        <div className="p-6 bg-gray-50/30 border-t border-gray-100 flex items-center gap-2 text-[10px] text-gray-400">
          <AlertCircle size={14} />
          Mapel yang masih digunakan kelas tidak dapat dihapus.
        </div>
      </div>

      {/* Modal Tambah/Ubah */}
      {isModalOpen && (
        <div className="fixed inset-0 bg-gray-900/50 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-2xl w-full max-w-md shadow-2xl overflow-hidden animate-in fade-in zoom-in duration-200">
            <div className="p-6 border-b border-gray-100 flex justify-between items-center">
              <h3 className="text-xl font-bold text-gray-900">
                {currentSubject?.id ? 'Ubah Mapel' : 'Tambah Mapel'}
              </h3>
              <button onClick={() => setIsModalOpen(false)} className="text-gray-400 hover:text-gray-600 transition-colors">
                <X size={24} />
              </button>
            </div>
            
            <form onSubmit={handleSubmit} className="p-6 space-y-4">
              <div>
                <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-2">Nama Mapel</label>
                <input 
                  autoFocus
                  required
                  type="text" 
                  value={currentSubject?.name || ''}
                  onChange={(e) => setCurrentSubject(prev => ({ ...prev!, name: e.target.value }))}
                  placeholder="Contoh: Pemrograman Dasar"
                  className="w-full px-4 py-3 bg-gray-50 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                />
              </div>
              
              <div className="flex gap-3 pt-4">
                <button 
                  type="button"
                  onClick={() => setIsModalOpen(false)}
                  className="flex-1 px-6 py-3 bg-gray-100 text-gray-600 rounded-xl font-bold hover:bg-gray-200 transition-colors"
                >
                  Batal
                </button>
                <button 
                  type="submit"
                  disabled={submitting}
                  className="flex-1 px-6 py-3 bg-primary text-white rounded-xl font-bold hover:bg-primary-light transition-colors flex items-center justify-center gap-2"
                >
                  {submitting && <RotateCw size={16} className="animate-spin" />}
                  Simpan
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default SubjectPage;
