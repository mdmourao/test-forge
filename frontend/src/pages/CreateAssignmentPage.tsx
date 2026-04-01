import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { assignmentApi } from '../api/client'
import { Upload } from 'lucide-react'

export default function CreateAssignmentPage() {
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [language, setLanguage] = useState('java')
  const [maxMemoryMb, setMaxMemoryMb] = useState(512)
  const [timeoutSeconds, setTimeoutSeconds] = useState(180)
  const [file, setFile] = useState<File | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!file) {
      setError('Please upload a test files zip')
      return
    }

    setError('')
    setLoading(true)

    const formData = new FormData()
    formData.append('name', name)
    formData.append('description', description)
    formData.append('language', language)
    formData.append('max_memory_mb', maxMemoryMb.toString())
    formData.append('timeout_seconds', timeoutSeconds.toString())
    formData.append('test_files', file)

    try {
      const res = await assignmentApi.create(formData)
      navigate(`/assignments/${res.data.id}`)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to create assignment')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="max-w-2xl mx-auto">
      <h1 className="text-2xl font-bold text-gray-900 mb-6">Create Assignment</h1>

      {error && (
        <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded mb-4 text-sm">
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit} className="bg-white rounded-lg border border-gray-200 p-6 space-y-5">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Assignment Name</label>
          <input
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
            placeholder="e.g., Lab 1 - Calculator"
            required
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Description</label>
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            rows={3}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
            placeholder="Assignment description..."
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Language</label>
          <select
            value={language}
            onChange={(e) => setLanguage(e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
          >
            <option value="java">Java (Maven / Gradle)</option>
            <option value="golang">Go</option>
            <option value="python">Python (pytest)</option>
          </select>
        </div>

        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Max Memory (MB)</label>
            <input
              type="number"
              value={maxMemoryMb}
              onChange={(e) => setMaxMemoryMb(parseInt(e.target.value) || 512)}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
              min={64}
              max={2048}
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Timeout (seconds)</label>
            <input
              type="number"
              value={timeoutSeconds}
              onChange={(e) => setTimeoutSeconds(parseInt(e.target.value) || 180)}
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-indigo-500"
              min={10}
              max={600}
            />
          </div>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Test Files (ZIP)</label>
          <div className="mt-1 flex justify-center px-6 pt-5 pb-6 border-2 border-gray-300 border-dashed rounded-md hover:border-indigo-400 transition-colors">
            <div className="space-y-1 text-center">
              <Upload className="mx-auto h-10 w-10 text-gray-400" />
              <div className="text-sm text-gray-600">
                {file ? (
                  <span className="text-indigo-600 font-medium">{file.name}</span>
                ) : (
                  <label className="cursor-pointer text-indigo-600 hover:text-indigo-500 font-medium">
                    Upload a zip file
                    <input
                      type="file"
                      className="sr-only"
                      accept=".zip"
                      onChange={(e) => setFile(e.target.files?.[0] || null)}
                    />
                  </label>
                )}
              </div>
              <p className="text-xs text-gray-500">
                {language === 'java' && 'Include pom.xml or build.gradle and Test*.java files'}
                {language === 'golang' && 'Include go.mod and *_test.go files'}
                {language === 'python' && 'Include test_*.py files and optional requirements.txt'}
              </p>
            </div>
          </div>
        </div>

        <button
          type="submit"
          disabled={loading}
          className="w-full bg-indigo-600 text-white py-2 px-4 rounded-md hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 disabled:opacity-50 font-medium"
        >
          {loading ? 'Creating...' : 'Create Assignment'}
        </button>
      </form>
    </div>
  )
}
