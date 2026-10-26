import React from 'react';
import { Link, useLocation } from 'react-router-dom';
import { 
  LayoutDashboard, 
  Users, 
  GraduationCap, 
  BookOpen, 
  Settings, 
  ClipboardList, 
  UserCircle, 
  LogOut,
  Eye
} from 'lucide-react';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

interface SidebarItemProps {
  icon: React.ReactNode;
  label: string;
  to: string;
  active?: boolean;
}

const SidebarItem = ({ icon, label, to, active }: SidebarItemProps) => (
  <Link
    to={to}
    className={cn(
      "flex items-center gap-3 px-4 py-2.5 rounded-lg transition-colors",
      active 
        ? "bg-primary-lighter text-primary font-medium" 
        : "text-gray-500 hover:bg-gray-100"
    )}
  >
    {icon}
    <span>{label}</span>
  </Link>
);

const AdminLayout: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const location = useLocation();

  const menuItems = [
    { icon: <LayoutDashboard size={20} />, label: 'Dashboard', to: '/admin' },
    { icon: <Users size={20} />, label: 'Pengguna', to: '/admin/users' },
    { icon: <GraduationCap size={20} />, label: 'Kelas', to: '/admin/classes' },
    { icon: <BookOpen size={20} />, label: 'Mapel', to: '/admin/subjects' },
    { icon: <Settings size={20} />, label: 'Pengaturan Sistem', to: '/admin/settings' },
    { icon: <ClipboardList size={20} />, label: 'Log Audit', to: '/admin/audit-logs' },
    { icon: <UserCircle size={20} />, label: 'Profil', to: '/admin/profile' },
  ];

  return (
    <div className="flex min-h-screen bg-gray-50">
      <aside className="w-64 bg-white border-r border-gray-200 flex flex-col shadow-sm">
        <div className="p-6 flex items-center gap-2 mb-8">
          <div className="w-8 h-8 bg-primary rounded-lg flex items-center justify-center text-white">
            <Eye size={20} />
          </div>
          <span className="text-xl font-bold text-primary tracking-tight">LearnTrace</span>
        </div>

        <nav className="flex-1 px-4 space-y-1">
          <p className="text-[10px] font-bold text-gray-400 uppercase tracking-widest px-4 mb-2">Administrasi</p>
          {menuItems.map((item) => (
            <SidebarItem 
              key={item.to}
              {...item}
              active={location.pathname === item.to}
            />
          ))}
        </nav>

        <div className="p-4 border-t border-gray-100 mt-auto">
          <div className="flex items-center gap-3 p-2 bg-gray-50 rounded-xl">
            <div className="w-10 h-10 rounded-full bg-primary text-white flex items-center justify-center font-bold">
              AL
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm font-bold text-gray-900 truncate">Admin LearnTrace</p>
              <p className="text-[10px] text-gray-500 truncate uppercase font-bold tracking-widest">Admin</p>
            </div>
            <button className="text-gray-400 hover:text-red-500 transition-colors">
              <LogOut size={18} />
            </button>
          </div>
        </div>
      </aside>

      <main className="flex-1 overflow-y-auto">
        {children}
      </main>
    </div>
  );
};

export default AdminLayout;
