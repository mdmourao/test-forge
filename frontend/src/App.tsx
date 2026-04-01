import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuth } from './context/AuthContext'
import Navbar from './components/Navbar'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import AssignmentsPage from './pages/AssignmentsPage'
import AssignmentDetailPage from './pages/AssignmentDetailPage'
import CreateAssignmentPage from './pages/CreateAssignmentPage'
import SubmissionsPage from './pages/SubmissionsPage'
import BuildReportPage from './pages/BuildReportPage'

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { user, isLoading } = useAuth()
  if (isLoading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600" />
      </div>
    )
  }
  return user ? <>{children}</> : <Navigate to="/login" />
}

function App() {
  const { user } = useAuth()

  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar />
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <Routes>
          <Route path="/login" element={user ? <Navigate to="/assignments" /> : <LoginPage />} />
          <Route path="/register" element={user ? <Navigate to="/assignments" /> : <RegisterPage />} />
          <Route path="/" element={<Navigate to="/assignments" />} />
          <Route path="/assignments" element={<ProtectedRoute><AssignmentsPage /></ProtectedRoute>} />
          <Route path="/assignments/new" element={<ProtectedRoute><CreateAssignmentPage /></ProtectedRoute>} />
          <Route path="/assignments/:id" element={<ProtectedRoute><AssignmentDetailPage /></ProtectedRoute>} />
          <Route path="/submissions" element={<ProtectedRoute><SubmissionsPage /></ProtectedRoute>} />
          <Route path="/submissions/:id/report" element={<ProtectedRoute><BuildReportPage /></ProtectedRoute>} />
        </Routes>
      </main>
    </div>
  )
}

export default App
