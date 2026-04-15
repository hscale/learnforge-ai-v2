import { useEffect, useState, useRef, useCallback } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { getValidToken } from '../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9093'

// ─── Types ──────────────────────────────────────────────────

interface StepInfo {
  name: string
  status: 'pending' | 'running' | 'completed' | 'failed' | 'waiting'
  message?: string
  startedAt?: string
  completedAt?: string
  durationMs?: number
}

interface WorkflowNode {
  id: string
  label: string
  status: string
  dependsOn?: string[]
}

interface Job {
  id: string
  status: string
  courseId?: string
  progress: number
  steps: StepInfo[]
  workflow?: WorkflowNode[]
  outline?: string
  error?: string
  createdAt?: string
}

// ─── Constants ──────────────────────────────────────────────

const PIPELINE_STEPS = [
  { key: 'parse', label: 'Phân tích tài liệu' },
  { key: 'outline', label: 'Tạo dàn bài khóa học' },
  { key: 'review', label: 'Đánh giá dàn bài' },
  { key: 'lessons', label: 'Tạo nội dung bài học' },
  { key: 'quizzes', label: 'Tạo câu hỏi kiểm tra' },
  { key: 'glossary', label: 'Tạo bảng thuật ngữ' },
  { key: 'summaries', label: 'Tạo tóm tắt bài học' },
  { key: 'illustrations', label: 'Tạo hình minh họa' },
  { key: 'audio', label: 'Tạo audio bài giảng' },
  { key: 'package', label: 'Đóng gói khóa học' },
]

const STATUS_CONFIG: Record<string, { color: string; icon: string }> = {
  pending:   { color: '#9ca3af', icon: '○' },
  running:   { color: '#3b82f6', icon: '◉' },
  completed: { color: '#22c55e', icon: '✓' },
  failed:    { color: '#ef4444', icon: '✗' },
  waiting:   { color: '#f59e0b', icon: '⏳' },
}

// ─── Styles ─────────────────────────────────────────────────

const styles = {
  container: {
    maxWidth: 720,
    margin: '0 auto',
    padding: '40px 24px',
    fontFamily: 'var(--font-family, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif)',
    color: 'var(--text-primary, #1f2937)',
  } as React.CSSProperties,

  header: {
    textAlign: 'center' as const,
    marginBottom: 32,
  } as React.CSSProperties,

  title: {
    fontSize: 24,
    fontWeight: 600,
    marginBottom: 8,
    color: 'var(--text-primary, #111827)',
  } as React.CSSProperties,

  elapsed: {
    fontSize: 14,
    color: 'var(--text-secondary, #6b7280)',
  } as React.CSSProperties,

  progressBarOuter: {
    width: '100%',
    height: 8,
    backgroundColor: 'var(--bg-tertiary, #e5e7eb)',
    borderRadius: 4,
    overflow: 'hidden' as const,
    marginBottom: 32,
  } as React.CSSProperties,

  progressBarInner: (pct: number) => ({
    width: `${pct}%`,
    height: '100%',
    backgroundColor: 'var(--color-primary, #3b82f6)',
    borderRadius: 4,
    transition: 'width 0.4s ease',
  }) as React.CSSProperties,

  stepsList: {
    listStyle: 'none',
    padding: 0,
    margin: 0,
    marginBottom: 32,
  } as React.CSSProperties,

  stepItem: (status: string) => ({
    display: 'flex',
    alignItems: 'center',
    gap: 12,
    padding: '10px 12px',
    borderRadius: 8,
    marginBottom: 4,
    backgroundColor: status === 'running'
      ? 'var(--bg-highlight, rgba(59,130,246,0.06))'
      : 'transparent',
    transition: 'background-color 0.2s',
  }) as React.CSSProperties,

  stepIcon: (status: string) => ({
    width: 28,
    height: 28,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    fontSize: 16,
    fontWeight: 700,
    color: STATUS_CONFIG[status]?.color ?? '#9ca3af',
    flexShrink: 0,
    animation: status === 'running' ? 'lfPulse 1.2s ease-in-out infinite' : 'none',
  }) as React.CSSProperties,

  stepLabel: {
    flex: 1,
    fontSize: 14,
    fontWeight: 500,
  } as React.CSSProperties,

  stepMeta: {
    fontSize: 12,
    color: 'var(--text-tertiary, #9ca3af)',
    textAlign: 'right' as const,
    minWidth: 80,
  } as React.CSSProperties,

  stepMessage: {
    fontSize: 12,
    color: 'var(--text-secondary, #6b7280)',
    marginTop: 2,
  } as React.CSSProperties,

  toggleBtn: {
    background: 'none',
    border: '1px solid var(--border-color, #e5e7eb)',
    borderRadius: 6,
    padding: '6px 14px',
    fontSize: 13,
    cursor: 'pointer',
    color: 'var(--text-secondary, #6b7280)',
    marginBottom: 16,
  } as React.CSSProperties,

  workflowContainer: {
    padding: 16,
    backgroundColor: 'var(--bg-secondary, #f9fafb)',
    borderRadius: 8,
    marginBottom: 32,
    fontSize: 13,
    fontFamily: 'monospace',
    overflowX: 'auto' as const,
  } as React.CSSProperties,

  workflowNode: (status: string) => ({
    display: 'inline-block',
    padding: '4px 10px',
    margin: 4,
    borderRadius: 4,
    fontSize: 12,
    fontWeight: 500,
    color: '#fff',
    backgroundColor: STATUS_CONFIG[status]?.color ?? '#9ca3af',
  }) as React.CSSProperties,

  reviewCard: {
    border: '2px solid var(--color-warning, #f59e0b)',
    borderRadius: 12,
    padding: 24,
    marginBottom: 32,
    backgroundColor: 'var(--bg-warning, #fffbeb)',
  } as React.CSSProperties,

  reviewTitle: {
    fontSize: 18,
    fontWeight: 600,
    marginBottom: 12,
    color: 'var(--text-primary, #111827)',
  } as React.CSSProperties,

  reviewOutline: {
    whiteSpace: 'pre-wrap' as const,
    fontSize: 13,
    lineHeight: 1.6,
    padding: 16,
    backgroundColor: 'var(--bg-primary, #fff)',
    borderRadius: 8,
    border: '1px solid var(--border-color, #e5e7eb)',
    marginBottom: 16,
    maxHeight: 300,
    overflowY: 'auto' as const,
  } as React.CSSProperties,

  reviewActions: {
    display: 'flex',
    gap: 12,
    justifyContent: 'flex-end',
  } as React.CSSProperties,

  btnApprove: {
    padding: '10px 24px',
    borderRadius: 8,
    border: 'none',
    fontSize: 14,
    fontWeight: 600,
    cursor: 'pointer',
    color: '#fff',
    backgroundColor: '#22c55e',
  } as React.CSSProperties,

  btnReject: {
    padding: '10px 24px',
    borderRadius: 8,
    border: 'none',
    fontSize: 14,
    fontWeight: 600,
    cursor: 'pointer',
    color: '#fff',
    backgroundColor: '#ef4444',
  } as React.CSSProperties,

  errorBanner: {
    padding: 16,
    borderRadius: 8,
    backgroundColor: 'var(--bg-error, #fef2f2)',
    border: '1px solid var(--border-error, #fca5a5)',
    color: '#dc2626',
    fontSize: 14,
    marginBottom: 24,
  } as React.CSSProperties,
}

// ─── Helpers ────────────────────────────────────────────────

function formatElapsed(seconds: number): string {
  const m = Math.floor(seconds / 60)
  const s = seconds % 60
  return m > 0 ? `${m} phút ${s} giây` : `${s} giây`
}

function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`
  const s = (ms / 1000).toFixed(1)
  return `${s}s`
}

// ─── Component ──────────────────────────────────────────────

export default function LFProgressPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()

  const [job, setJob] = useState<Job | null>(null)
  const [elapsed, setElapsed] = useState(0)
  const [showWorkflow, setShowWorkflow] = useState(false)
  const [reviewLoading, setReviewLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null)

  // Elapsed time counter
  useEffect(() => {
    timerRef.current = setInterval(() => {
      setElapsed((prev) => prev + 1)
    }, 1000)
    return () => {
      if (timerRef.current) clearInterval(timerRef.current)
    }
  }, [])

  // Polling for job status
  useEffect(() => {
    if (!id) return

    const poll = async () => {
      try {
        const token = await getValidToken()
        const res = await fetch(`${API_URL}/learnforge/jobs/${id}`, {
          headers: { Authorization: 'Bearer ' + token },
        })
        if (!res.ok) {
          setError(`Lỗi khi tải trạng thái: ${res.status}`)
          return
        }
        const data: Job = await res.json()
        setJob(data)
        setError(null)

        if (data.status === 'completed' || data.status === 'failed') {
          if (intervalRef.current) clearInterval(intervalRef.current)
          if (timerRef.current) clearInterval(timerRef.current)
        }
      } catch (err) {
        setError('Không thể kết nối đến server')
      }
    }

    poll()
    intervalRef.current = setInterval(poll, 1000)

    return () => {
      if (intervalRef.current) clearInterval(intervalRef.current)
    }
  }, [id])

  // Auto-redirect on completion
  useEffect(() => {
    if (job?.status === 'completed' && job.courseId) {
      const timer = setTimeout(() => {
        navigate(`/learnforge/course/${job.courseId}`)
      }, 1500)
      return () => clearTimeout(timer)
    }
  }, [job?.status, job?.courseId, navigate])

  // Review action handler
  const handleReview = useCallback(
    async (action: 'approve' | 'reject') => {
      if (!id) return
      setReviewLoading(true)
      try {
        const token = await getValidToken()
        const res = await fetch(`${API_URL}/learnforge/jobs/${id}/review`, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            Authorization: 'Bearer ' + token,
          },
          body: JSON.stringify({ action }),
        })
        if (!res.ok) {
          setError(`Lỗi khi gửi đánh giá: ${res.status}`)
        }
      } catch {
        setError('Không thể gửi đánh giá')
      } finally {
        setReviewLoading(false)
      }
    },
    [id],
  )

  // Build step status map from job
  const stepStatusMap: Record<string, StepInfo> = {}
  if (job?.steps) {
    for (const step of job.steps) {
      stepStatusMap[step.name] = step
    }
  }

  const completedCount = PIPELINE_STEPS.filter(
    (s) => stepStatusMap[s.key]?.status === 'completed',
  ).length
  const progressPct = job?.progress ?? Math.round((completedCount / PIPELINE_STEPS.length) * 100)

  return (
    <>
      {/* Pulse animation for running steps */}
      <style>{`
        @keyframes lfPulse {
          0%, 100% { opacity: 1; transform: scale(1); }
          50% { opacity: 0.5; transform: scale(1.15); }
        }
      `}</style>

      <div style={styles.container}>
        {/* Header */}
        <div style={styles.header}>
          <div style={styles.title}>
            {job?.status === 'completed'
              ? 'Khóa học đã sẵn sàng!'
              : job?.status === 'failed'
                ? 'Tạo khóa học thất bại'
                : job?.status === 'waiting_review'
                  ? 'Chờ xác nhận dàn bài'
                  : 'Đang tạo khóa học...'}
          </div>
          <div style={styles.elapsed}>
            Thời gian: {formatElapsed(elapsed)}
          </div>
        </div>

        {/* Error banner */}
        {error && <div style={styles.errorBanner}>{error}</div>}

        {/* Progress bar */}
        <div style={styles.progressBarOuter}>
          <div style={styles.progressBarInner(progressPct)} />
        </div>

        {/* Steps list */}
        <ul style={styles.stepsList}>
          {PIPELINE_STEPS.map((step) => {
            const info = stepStatusMap[step.key]
            const status = info?.status ?? 'pending'
            const cfg = STATUS_CONFIG[status] ?? STATUS_CONFIG.pending

            return (
              <li key={step.key} style={styles.stepItem(status)}>
                <span style={styles.stepIcon(status)}>{cfg.icon}</span>
                <div style={{ flex: 1 }}>
                  <div style={styles.stepLabel}>{step.label}</div>
                  {info?.message && (
                    <div style={styles.stepMessage}>{info.message}</div>
                  )}
                </div>
                <div style={styles.stepMeta}>
                  {info?.durationMs != null && status === 'completed'
                    ? formatDuration(info.durationMs)
                    : status === 'running'
                      ? 'Đang xử lý...'
                      : ''}
                </div>
              </li>
            )
          })}
        </ul>

        {/* Workflow visualization toggle */}
        {job?.workflow && job.workflow.length > 0 && (
          <>
            <button
              style={styles.toggleBtn}
              onClick={() => setShowWorkflow((v) => !v)}
            >
              {showWorkflow ? 'Ẩn sơ đồ workflow' : 'Xem sơ đồ workflow'}
            </button>
            {showWorkflow && (
              <div style={styles.workflowContainer}>
                {job.workflow.map((node) => (
                  <span key={node.id} style={styles.workflowNode(node.status)}>
                    {node.label}
                    {node.dependsOn && node.dependsOn.length > 0 && (
                      <span style={{ opacity: 0.7, marginLeft: 6 }}>
                        ← {node.dependsOn.join(', ')}
                      </span>
                    )}
                  </span>
                ))}
              </div>
            )}
          </>
        )}

        {/* Human review gate */}
        {job?.status === 'waiting_review' && (
          <div style={styles.reviewCard}>
            <div style={styles.reviewTitle}>Xác nhận dàn bài khóa học</div>
            {job.outline && (
              <div style={styles.reviewOutline}>{job.outline}</div>
            )}
            {!job.outline &&
              job.steps
                ?.filter((s) => s.name === 'outline' && s.status === 'completed')
                .map((s) => (
                  <div key={s.name} style={styles.reviewOutline}>
                    {s.message || 'Dàn bài đã được tạo. Vui lòng xác nhận để tiếp tục.'}
                  </div>
                ))}
            <div style={styles.reviewActions}>
              <button
                style={styles.btnReject}
                disabled={reviewLoading}
                onClick={() => handleReview('reject')}
              >
                {reviewLoading ? '...' : 'Từ chối'}
              </button>
              <button
                style={styles.btnApprove}
                disabled={reviewLoading}
                onClick={() => handleReview('approve')}
              >
                {reviewLoading ? '...' : 'Phê duyệt'}
              </button>
            </div>
          </div>
        )}

        {/* Completed message */}
        {job?.status === 'completed' && (
          <div
            style={{
              textAlign: 'center',
              padding: 24,
              color: '#22c55e',
              fontSize: 15,
              fontWeight: 500,
            }}
          >
            Đang chuyển đến trang khóa học...
          </div>
        )}

        {/* Failed message */}
        {job?.status === 'failed' && (
          <div style={styles.errorBanner}>
            {job.error || 'Đã xảy ra lỗi trong quá trình tạo khóa học.'}
          </div>
        )}
      </div>
    </>
  )
}
