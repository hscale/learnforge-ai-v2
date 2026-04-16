import { useState, useEffect, useRef, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { getValidToken } from '../graphql/client'
import MemorySearchBar from '../components/MemorySearchBar'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9093'

async function apiFetch(path: string, options?: RequestInit) {
  const token = await getValidToken()
  return fetch(API_URL + path, {
    ...options,
    headers: {
      ...options?.headers,
      ...(token ? { Authorization: 'Bearer ' + token } : {}),
    },
  })
}

const AUDIENCES = [
  'Tất cả nhân viên',
  'Kỹ thuật viên',
  'Nhân viên bán hàng',
  'Quản lý',
  'Nhân viên mới',
]

interface PendingReview {
  id: string
  title: string
  status: string
  createdAt: string
}

export default function LearnForgePage() {
  const { tokens } = useAuth()
  const navigate = useNavigate()

  // Form state
  const [topic, setTopic] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [audience, setAudience] = useState(AUDIENCES[0])
  const [autoApprove, setAutoApprove] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  // Drag state
  const [dragOver, setDragOver] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)

  // Recent activity
  const [pendingReviews, setPendingReviews] = useState<PendingReview[]>([])
  const [pendingCount, setPendingCount] = useState(0)
  const [loadingReviews, setLoadingReviews] = useState(false)

  const fetchPendingReviews = useCallback(async () => {
    setLoadingReviews(true)
    try {
      const res = await apiFetch('/learnforge/reviews/pending')
      if (res.ok) {
        const data = await res.json()
        setPendingReviews(data.tasks || data.items || [])
        setPendingCount(data.total || data.tasks?.length || 0)
      }
    } catch {
      // silently ignore
    } finally {
      setLoadingReviews(false)
    }
  }, [])

  useEffect(() => {
    fetchPendingReviews()
  }, [fetchPendingReviews])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!topic.trim() && !file) {
      setError('Vui lòng nhập chủ đề hoặc tải lên tài liệu.')
      return
    }
    setError('')
    setSubmitting(true)

    try {
      const formData = new FormData()
      if (topic.trim()) formData.append('topic', topic.trim())
      if (file) formData.append('file', file)
      formData.append('audience', audience)
      formData.append('auto_approve', String(autoApprove))

      const token = await getValidToken()
      const res = await fetch(API_URL + '/learnforge/generate', {
        method: 'POST',
        headers: {
          ...(token ? { Authorization: 'Bearer ' + token } : {}),
        },
        body: formData,
      })

      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body.error || `Lỗi ${res.status}`)
      }

      const data = await res.json()
      const jobId = data.jobId || data.id
      if (jobId) {
        navigate(`/learnforge/progress/${jobId}`)
      }
    } catch (err: any) {
      setError(err.message || 'Đã xảy ra lỗi. Vui lòng thử lại.')
    } finally {
      setSubmitting(false)
    }
  }

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setDragOver(false)
    const dropped = e.dataTransfer.files[0]
    if (dropped) setFile(dropped)
  }

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault()
    setDragOver(true)
  }

  const handleDragLeave = () => setDragOver(false)

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const selected = e.target.files?.[0]
    if (selected) setFile(selected)
  }

  const removeFile = () => {
    setFile(null)
    if (fileInputRef.current) fileInputRef.current.value = ''
  }

  return (
    <div style={{ padding: '2rem', maxWidth: 1200, margin: '0 auto' }}>
      {/* Header */}
      <div style={{ marginBottom: '2rem', textAlign: 'center' }}>
        <h1 style={{ fontSize: '1.75rem', fontWeight: 700, color: 'var(--text)', margin: 0 }}>
          LearnForge AI
        </h1>
        <p style={{ color: 'var(--text-light)', marginTop: '0.5rem', fontSize: '0.95rem' }}>
          AI-Powered Course Generator for TASCO L&D
        </p>
      </div>

      {/* Semantic Course Search (Memorix) */}
      <MemorySearchBar />

      {/* Two-column layout */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '2rem', alignItems: 'start' }}>
        {/* Left: Upload Form */}
        <div
          style={{
            background: 'var(--bg-card)',
            border: '1px solid var(--border)',
            borderRadius: 12,
            padding: '1.5rem',
          }}
        >
          <h2 style={{ fontSize: '1.1rem', fontWeight: 600, color: 'var(--text)', marginTop: 0, marginBottom: '1.25rem' }}>
            Tạo khóa học mới
          </h2>

          <form onSubmit={handleSubmit}>
            {/* Topic */}
            <label style={{ display: 'block', fontSize: '0.85rem', fontWeight: 500, color: 'var(--text)', marginBottom: '0.4rem' }}>
              Chủ đề
            </label>
            <textarea
              value={topic}
              onChange={(e) => setTopic(e.target.value)}
              placeholder="Ví dụ: Quy trình kiểm tra xe trước khi giao khách hàng"
              rows={3}
              style={{
                width: '100%',
                padding: '0.65rem 0.75rem',
                border: '1px solid var(--border)',
                borderRadius: 8,
                background: 'var(--bg)',
                color: 'var(--text)',
                fontSize: '0.9rem',
                resize: 'vertical',
                boxSizing: 'border-box',
                fontFamily: 'inherit',
              }}
            />

            {/* Divider */}
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem', margin: '1rem 0' }}>
              <div style={{ flex: 1, height: 1, background: 'var(--border)' }} />
              <span style={{ fontSize: '0.8rem', color: 'var(--text-light)' }}>hoặc tải tài liệu</span>
              <div style={{ flex: 1, height: 1, background: 'var(--border)' }} />
            </div>

            {/* File upload */}
            <div
              onDrop={handleDrop}
              onDragOver={handleDragOver}
              onDragLeave={handleDragLeave}
              onClick={() => fileInputRef.current?.click()}
              style={{
                border: `2px dashed ${dragOver ? 'var(--primary)' : 'var(--border)'}`,
                borderRadius: 8,
                padding: '1.25rem',
                textAlign: 'center',
                cursor: 'pointer',
                background: dragOver ? 'var(--primary-hover)' : 'var(--bg)',
                transition: 'border-color 0.2s, background 0.2s',
              }}
            >
              <input
                ref={fileInputRef}
                type="file"
                accept=".pdf,.jpg,.png,.docx"
                onChange={handleFileChange}
                style={{ display: 'none' }}
              />
              {file ? (
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', gap: '0.5rem' }}>
                  <span style={{ fontSize: '0.9rem', color: 'var(--text)' }}>{file.name}</span>
                  <button
                    type="button"
                    onClick={(e) => { e.stopPropagation(); removeFile() }}
                    style={{
                      background: 'none',
                      border: 'none',
                      color: 'var(--text-light)',
                      cursor: 'pointer',
                      fontSize: '1rem',
                      padding: '0 0.25rem',
                    }}
                  >
                    x
                  </button>
                </div>
              ) : (
                <>
                  <p style={{ margin: 0, fontSize: '0.9rem', color: 'var(--text-light)' }}>
                    Kéo thả file vào đây hoặc nhấn để chọn
                  </p>
                  <p style={{ margin: '0.3rem 0 0', fontSize: '0.75rem', color: 'var(--text-light)', opacity: 0.7 }}>
                    PDF, JPG, PNG, DOCX
                  </p>
                </>
              )}
            </div>

            {/* Audience */}
            <label style={{ display: 'block', fontSize: '0.85rem', fontWeight: 500, color: 'var(--text)', marginTop: '1rem', marginBottom: '0.4rem' }}>
              Đối tượng
            </label>
            <select
              value={audience}
              onChange={(e) => setAudience(e.target.value)}
              style={{
                width: '100%',
                padding: '0.6rem 0.75rem',
                border: '1px solid var(--border)',
                borderRadius: 8,
                background: 'var(--bg)',
                color: 'var(--text)',
                fontSize: '0.9rem',
                boxSizing: 'border-box',
              }}
            >
              {AUDIENCES.map((a) => (
                <option key={a} value={a}>{a}</option>
              ))}
            </select>

            {/* Auto approve */}
            <label
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: '0.5rem',
                marginTop: '1rem',
                fontSize: '0.85rem',
                color: 'var(--text)',
                cursor: 'pointer',
              }}
            >
              <input
                type="checkbox"
                checked={autoApprove}
                onChange={(e) => setAutoApprove(e.target.checked)}
                style={{ accentColor: 'var(--primary)' }}
              />
              Tự động duyệt đề cương
            </label>

            {/* Error */}
            {error && (
              <p style={{ color: '#ef4444', fontSize: '0.85rem', marginTop: '0.75rem', marginBottom: 0 }}>
                {error}
              </p>
            )}

            {/* Submit */}
            <button
              type="submit"
              disabled={submitting}
              style={{
                width: '100%',
                marginTop: '1.25rem',
                padding: '0.7rem',
                background: submitting ? 'var(--border)' : 'var(--primary)',
                color: '#fff',
                border: 'none',
                borderRadius: 8,
                fontSize: '0.95rem',
                fontWeight: 600,
                cursor: submitting ? 'not-allowed' : 'pointer',
                transition: 'background 0.2s',
              }}
              onMouseEnter={(e) => { if (!submitting) (e.currentTarget.style.background = 'var(--primary-hover)') }}
              onMouseLeave={(e) => { if (!submitting) (e.currentTarget.style.background = 'var(--primary)') }}
            >
              {submitting ? 'Đang tạo...' : 'Tạo khóa học'}
            </button>
          </form>
        </div>

        {/* Right: Recent Activity */}
        <div
          style={{
            background: 'var(--bg-card)',
            border: '1px solid var(--border)',
            borderRadius: 12,
            padding: '1.5rem',
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '1.25rem' }}>
            <h2 style={{ fontSize: '1.1rem', fontWeight: 600, color: 'var(--text)', margin: 0 }}>
              Chờ duyệt
            </h2>
            {pendingCount > 0 && (
              <span
                style={{
                  background: 'var(--primary)',
                  color: '#fff',
                  fontSize: '0.75rem',
                  fontWeight: 600,
                  padding: '0.2rem 0.6rem',
                  borderRadius: 12,
                }}
              >
                {pendingCount}
              </span>
            )}
          </div>

          {loadingReviews ? (
            <p style={{ color: 'var(--text-light)', fontSize: '0.9rem', margin: 0 }}>Đang tải...</p>
          ) : pendingReviews.length === 0 ? (
            <p style={{ color: 'var(--text-light)', fontSize: '0.9rem', margin: 0 }}>
              Không có mục nào chờ duyệt.
            </p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
              {pendingReviews.map((item) => (
                <div
                  key={item.id}
                  style={{
                    padding: '0.85rem 1rem',
                    background: 'var(--bg)',
                    border: '1px solid var(--border)',
                    borderRadius: 8,
                    cursor: 'pointer',
                    transition: 'border-color 0.2s',
                  }}
                  onClick={() => navigate(`/learnforge/review/${item.id}`)}
                  onMouseEnter={(e) => (e.currentTarget.style.borderColor = 'var(--primary)')}
                  onMouseLeave={(e) => (e.currentTarget.style.borderColor = 'var(--border)')}
                >
                  <p style={{ margin: 0, fontSize: '0.9rem', fontWeight: 500, color: 'var(--text)' }}>
                    {item.title}
                  </p>
                  <p style={{ margin: '0.25rem 0 0', fontSize: '0.75rem', color: 'var(--text-light)' }}>
                    {item.createdAt ? new Date(item.createdAt).toLocaleDateString('vi-VN') : ''}
                  </p>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
