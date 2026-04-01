import { useState, useCallback } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { assignmentApi, submissionApi } from '../api/client'
import type { Submission } from '../api/client'
import { useAuth } from '../context/AuthContext'
import LanguageBadge from '../components/LanguageBadge'
import StatusBadge from '../components/StatusBadge'
import { Upload, Clock, Cpu, Timer } from 'lucide-react'

export default function AssignmentDetailPage() {
  const { id } = useParams<{ id: string }>()
  const { user } = useAuth()
  const [file, setFile] = useState<File | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState('')

  const { data: assignment, isLoading: assignmentLoading } = useQuery({
    queryKey: ['assignment', id],
    queryFn: () => assignmentApi.get(id!).then(r => r.data),
  })

  const { data: submissions, refetch: refetchSubmissions } = useQuery({
    queryKey: ['submissions', id],
    queryFn: () => submissionApi.list(id!).then(r => r.data),
    refetchInterval: 5000, // Poll for status updates
  })

  const handleSubmit = useCallback(async () => {
    if (!file || !id) return

    setSubmitting(true)
    setSubmitError('')

    const formData = new FormData()
    formData.append('submission', file)

    try {
      await submissionApi.submit(id, formData)
      setFile(null)
      refetchSubmissions()
    } catch (err: any) {
      setSubmitError(err.response?.data?.error || 'Failed to submit')
    } finally {
      setSubmitting(false)
    }
  }, [file, id, refetchSubmissions])

  if (assignmentLoading) {
    return (
      <div className="flex items-center justify-center py-12">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600" />
      </div>
    )
  }

  if (!assignment) {
    return <div className="text-center py-12 text-gray-500">Assignment not found</div>
  }

  return (
    <div>
      {/* Assignment Header */}
      <div className="bg-white rounded-lg border border-gray-200 p-6 mb-6">
        <div className="flex items-start justify-between mb-4">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">{assignment.name}</h1>
            <p className="text-gray-500 mt-1">By {assignment.teacher?.username}</p>
          </div>
          <LanguageBadge language={assignment.language} />
        </div>

        {assignment.description && (
          <p className="text-gray-600 mb-4">{assignment.description}</p>
        )}

        <div className="flex gap-6 text-sm text-gray-500">
          <div className="flex items-center gap-1">
            <Cpu className="h-4 w-4" />
            {assignment.max_memory_mb} MB memory
          </div>
          <div className="flex items-center gap-1">
            <Timer className="h-4 w-4" />
            {assignment.timeout_seconds}s timeout
          </div>
          {assignment.due_date && (
            <div className="flex items-center gap-1">
              <Clock className="h-4 w-4" />
              Due: {new Date(assignment.due_date).toLocaleString()}
            </div>
          )}
        </div>
      </div>

      {/* Submit Section (Student) */}
      {user?.role === 'student' && assignment.active && (
        <div className="bg-white rounded-lg border border-gray-200 p-6 mb-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Submit Your Code</h2>

          {submitError && (
            <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded mb-4 text-sm">
              {submitError}
            </div>
          )}

          <div className="flex items-center gap-4">
            <div className="flex-1">
              <div className="flex justify-center px-6 pt-5 pb-6 border-2 border-gray-300 border-dashed rounded-md hover:border-indigo-400 transition-colors">
                <div className="text-center">
                  <Upload className="mx-auto h-8 w-8 text-gray-400" />
                  <div className="mt-2 text-sm">
                    {file ? (
                      <span className="text-indigo-600 font-medium">{file.name}</span>
                    ) : (
                      <label className="cursor-pointer text-indigo-600 hover:text-indigo-500 font-medium">
                        Select a ZIP file
                        <input
                          type="file"
                          className="sr-only"
                          accept=".zip"
                          onChange={(e) => setFile(e.target.files?.[0] || null)}
                        />
                      </label>
                    )}
                  </div>
                </div>
              </div>
            </div>
            <button
              onClick={handleSubmit}
              disabled={!file || submitting}
              className="bg-indigo-600 text-white px-6 py-3 rounded-md hover:bg-indigo-700 disabled:opacity-50 font-medium"
            >
              {submitting ? 'Submitting...' : 'Submit'}
            </button>
          </div>
        </div>
      )}

      {/* Submissions List */}
      <div className="bg-white rounded-lg border border-gray-200 overflow-hidden">
        <div className="px-6 py-4 border-b border-gray-200">
          <h2 className="text-lg font-semibold text-gray-900">
            {user?.role === 'student' ? 'Your Submissions' : 'All Submissions'}
          </h2>
        </div>

        {!submissions?.length ? (
          <div className="px-6 py-8 text-center text-gray-500">
            No submissions yet
          </div>
        ) : (
          <div className="divide-y divide-gray-200">
            {submissions.map((submission: Submission) => (
              <Link
                key={submission.id}
                to={`/submissions/${submission.id}/report`}
                className="flex items-center justify-between px-6 py-4 hover:bg-gray-50 transition-colors"
              >
                <div className="flex items-center gap-4">
                  <StatusBadge status={submission.status} />
                  <div>
                    <span className="text-sm text-gray-900 font-medium">
                      {submission.id.slice(0, 8)}...
                    </span>
                    {submission.group?.members && (
                      <span className="text-xs text-gray-400 ml-2">
                        by {submission.group.members.map(m => m.user?.username).join(', ')}
                      </span>
                    )}
                  </div>
                </div>
                <div className="flex items-center gap-4 text-sm text-gray-500">
                  {submission.status_message && (
                    <span className="text-xs">{submission.status_message}</span>
                  )}
                  <span>{new Date(submission.submitted_at || submission.created_at).toLocaleString()}</span>
                </div>
              </Link>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
