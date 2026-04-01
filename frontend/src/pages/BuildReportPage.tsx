import { useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { submissionApi } from '../api/client'
import StatusBadge from '../components/StatusBadge'
import LanguageBadge from '../components/LanguageBadge'
import { CheckCircle, XCircle, ChevronDown, ChevronUp, ArrowLeft } from 'lucide-react'

export default function BuildReportPage() {
  const { id } = useParams<{ id: string }>()
  const [showLog, setShowLog] = useState(false)

  const { data: report, isLoading } = useQuery({
    queryKey: ['report', id],
    queryFn: () => submissionApi.getReport(id!).then(r => r.data),
    refetchInterval: (query) => {
      const status = query.state.data?.submission?.status
      return status === 'submitted' || status === 'building' ? 3000 : false
    },
  })

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-12">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600" />
      </div>
    )
  }

  if (!report) {
    return <div className="text-center py-12 text-gray-500">Report not found</div>
  }

  const { submission, reports, tests, build_log } = report

  // Get indicator reports
  const structureReport = reports?.find(r => r.indicator === 'structure')
  const compilationReport = reports?.find(r => r.indicator === 'compilation')
  const testReport = reports?.find(r => r.indicator === 'tests')

  return (
    <div>
      <Link
        to={`/assignments/${submission.assignment_id}`}
        className="inline-flex items-center gap-1 text-sm text-gray-500 hover:text-gray-700 mb-4"
      >
        <ArrowLeft className="h-4 w-4" />
        Back to assignment
      </Link>

      {/* Submission Header */}
      <div className="bg-white rounded-lg border border-gray-200 p-6 mb-6">
        <div className="flex items-start justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">Build Report</h1>
            <p className="text-gray-500 mt-1">
              {submission.assignment?.name || 'Assignment'}
              {' '}&mdash;{' '}
              Submission {submission.id.slice(0, 8)}
            </p>
          </div>
          <div className="flex items-center gap-3">
            {submission.assignment && <LanguageBadge language={submission.assignment.language} />}
            <StatusBadge status={submission.status} />
          </div>
        </div>

        {submission.status === 'submitted' || submission.status === 'building' ? (
          <div className="mt-6 flex items-center gap-3 text-indigo-600">
            <div className="animate-spin rounded-full h-5 w-5 border-b-2 border-indigo-600" />
            <span className="font-medium">
              {submission.status === 'submitted' ? 'Waiting in queue...' : 'Building and running tests...'}
            </span>
          </div>
        ) : null}
      </div>

      {/* Pipeline Steps */}
      {(structureReport || compilationReport || testReport) && (
        <div className="grid grid-cols-3 gap-4 mb-6">
          {[
            { report: structureReport, label: 'Structure', desc: 'Project structure validation' },
            { report: compilationReport, label: 'Compilation', desc: 'Code compilation' },
            { report: testReport, label: 'Tests', desc: testReport ? `${testReport.progress}/${testReport.goal} passed` : 'Test execution' },
          ].map(({ report: r, label, desc }) => (
            <div
              key={label}
              className={`bg-white rounded-lg border p-4 ${
                r?.status === 'ok' ? 'border-green-200 bg-green-50' :
                r?.status === 'nok' ? 'border-red-200 bg-red-50' :
                'border-gray-200'
              }`}
            >
              <div className="flex items-center gap-2 mb-1">
                {r?.status === 'ok' ? (
                  <CheckCircle className="h-5 w-5 text-green-600" />
                ) : r?.status === 'nok' ? (
                  <XCircle className="h-5 w-5 text-red-600" />
                ) : (
                  <div className="h-5 w-5 rounded-full border-2 border-gray-300" />
                )}
                <span className="font-medium text-gray-900">{label}</span>
              </div>
              <p className="text-sm text-gray-500 ml-7">{desc}</p>
              {r?.message && r.status === 'nok' && (
                <p className="text-sm text-red-600 mt-2 ml-7 break-all">{r.message}</p>
              )}
            </div>
          ))}
        </div>
      )}

      {/* Test Results Table */}
      {tests && tests.length > 0 && (
        <div className="bg-white rounded-lg border border-gray-200 overflow-hidden mb-6">
          <div className="px-6 py-4 border-b border-gray-200">
            <h2 className="text-lg font-semibold text-gray-900">Test Results</h2>
          </div>
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase w-8">Status</th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Test Name</th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Class</th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Duration</th>
              </tr>
            </thead>
            <tbody className="bg-white divide-y divide-gray-200">
              {tests.map((test, i) => (
                <tr key={i} className={test.passed ? '' : 'bg-red-50'}>
                  <td className="px-6 py-3">
                    {test.passed ? (
                      <CheckCircle className="h-5 w-5 text-green-600" />
                    ) : (
                      <XCircle className="h-5 w-5 text-red-600" />
                    )}
                  </td>
                  <td className="px-6 py-3">
                    <span className="text-sm font-medium text-gray-900">{test.test_name}</span>
                    {test.error_message && (
                      <pre className="mt-1 text-xs text-red-600 whitespace-pre-wrap max-h-32 overflow-auto">
                        {test.error_message}
                      </pre>
                    )}
                  </td>
                  <td className="px-6 py-3 text-sm text-gray-500">{test.class_name || '-'}</td>
                  <td className="px-6 py-3 text-sm text-gray-500">{test.duration_ms}ms</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Build Log */}
      {build_log?.raw_output && (
        <div className="bg-white rounded-lg border border-gray-200 overflow-hidden">
          <button
            onClick={() => setShowLog(!showLog)}
            className="w-full flex items-center justify-between px-6 py-4 hover:bg-gray-50 transition-colors"
          >
            <h2 className="text-lg font-semibold text-gray-900">Build Log</h2>
            {showLog ? <ChevronUp className="h-5 w-5" /> : <ChevronDown className="h-5 w-5" />}
          </button>
          {showLog && (
            <div className="border-t border-gray-200">
              <pre className="p-6 text-xs font-mono text-gray-700 bg-gray-900 text-gray-300 overflow-auto max-h-96 whitespace-pre-wrap">
                {build_log.raw_output}
              </pre>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
