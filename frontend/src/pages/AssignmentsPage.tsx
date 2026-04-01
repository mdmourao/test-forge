import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { assignmentApi } from '../api/client'
import { useAuth } from '../context/AuthContext'
import LanguageBadge from '../components/LanguageBadge'
import { Plus, BookOpen } from 'lucide-react'

export default function AssignmentsPage() {
  const { user } = useAuth()
  const { data: assignments, isLoading } = useQuery({
    queryKey: ['assignments'],
    queryFn: () => assignmentApi.list().then(r => r.data),
  })

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-12">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600" />
      </div>
    )
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Assignments</h1>
          <p className="text-gray-500 mt-1">
            {user?.role === 'student' ? 'Browse and submit to assignments' : 'Manage your assignments'}
          </p>
        </div>
        {user?.role !== 'student' && (
          <Link
            to="/assignments/new"
            className="inline-flex items-center gap-2 bg-indigo-600 text-white px-4 py-2 rounded-md hover:bg-indigo-700 text-sm font-medium"
          >
            <Plus className="h-4 w-4" />
            New Assignment
          </Link>
        )}
      </div>

      {!assignments?.length ? (
        <div className="text-center py-12 bg-white rounded-lg border border-gray-200">
          <BookOpen className="h-12 w-12 text-gray-400 mx-auto mb-4" />
          <h3 className="text-lg font-medium text-gray-900 mb-2">No assignments yet</h3>
          <p className="text-gray-500">
            {user?.role === 'student'
              ? 'No assignments are available at the moment.'
              : 'Create your first assignment to get started.'}
          </p>
        </div>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {assignments.map((assignment) => (
            <Link
              key={assignment.id}
              to={`/assignments/${assignment.id}`}
              className="block bg-white rounded-lg border border-gray-200 p-6 hover:shadow-md transition-shadow"
            >
              <div className="flex items-start justify-between mb-3">
                <h3 className="text-lg font-semibold text-gray-900 truncate">{assignment.name}</h3>
                <LanguageBadge language={assignment.language} />
              </div>
              <p className="text-gray-500 text-sm line-clamp-2 mb-4">
                {assignment.description || 'No description provided.'}
              </p>
              <div className="flex items-center justify-between text-xs text-gray-400">
                <span>By {assignment.teacher?.username || 'Unknown'}</span>
                {assignment.due_date && (
                  <span>Due: {new Date(assignment.due_date).toLocaleDateString()}</span>
                )}
              </div>
              {!assignment.active && (
                <span className="mt-2 inline-block px-2 py-0.5 bg-gray-100 text-gray-500 rounded text-xs">
                  Inactive
                </span>
              )}
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}
