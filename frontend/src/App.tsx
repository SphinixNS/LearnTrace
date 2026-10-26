import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import AdminLayout from './layouts/AdminLayout';
import AdminDashboard from './pages/AdminDashboard';
import SubjectPage from './pages/SubjectPage';
import UserPage from './pages/UserPage';

function App() {
  return (
    <Router>
      <Routes>
        {/* Public routes would go here */}
        
        {/* Admin routes */}
        <Route path="/admin" element={
          <AdminLayout>
            <AdminDashboard />
          </AdminLayout>
        } />
        <Route path="/admin/subjects" element={
          <AdminLayout>
            <SubjectPage />
          </AdminLayout>
        } />
        <Route path="/admin/users" element={
          <AdminLayout>
            <UserPage />
          </AdminLayout>
        } />
        
        {/* Fallback */}
        <Route path="*" element={<Navigate to="/admin" replace />} />
      </Routes>
    </Router>
  );
}

export default App
