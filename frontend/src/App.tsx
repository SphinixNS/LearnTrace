import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import AdminLayout from './layouts/AdminLayout';
import AdminDashboard from './pages/AdminDashboard';
import SubjectPage from './pages/SubjectPage';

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
        
        {/* Fallback */}
        <Route path="*" element={<Navigate to="/admin" replace />} />
      </Routes>
    </Router>
  );
}

export default App;
