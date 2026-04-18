import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { getValidToken } from '../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9093'

// Resolve a generated-asset URL (e.g. "/uploads/audio/<job>/lesson-1.mp3") to
// an absolute URL on the API origin. Pipeline-emitted URLs are relative; the
// frontend lives on a different host (learnforge.isobpms.com) than the API
// (learnforge-api.isobpms.com), so we must prefix or images / audio 404.
function mediaURL(u: string): string {
  if (!u) return u
  if (u.startsWith('http://') || u.startsWith('https://') || u.startsWith('blob:') || u.startsWith('data:')) return u
  return `${API_URL}${u.startsWith('/') ? '' : '/'}${u}`
}

// ─── Types ──────────────────────────────────────────────────

interface Course {
  id: string
  title: string
  description: string
  language: string
  total_lessons: number
  estimated_duration_minutes: number
  overall_summary: string
  lessons: Lesson[]
  glossary: Term[]
  intro_video_url?: string
  intro_video_prompt?: string
}

interface Lesson {
  index: number
  title: string
  objectives: string[]
  content: string
  key_takeaways: string[]
  practical_tip: string
  quiz: { mcq: any[]; true_false: any[]; fill_blank: any[] }
  summary: string
  illustration?: { url: string; alt_text: string }
  audio_url?: string
}

interface Term {
  term: string
  term_en: string
  definition: string
}

type TabId = 'overview' | 'lessons' | 'glossary'

// ─── Simple Markdown Renderer ───────────────────────────────

function renderMarkdown(md: string): JSX.Element[] {
  if (!md) return []
  const blocks = md.split(/\n\n+/)
  return blocks.map((block, bi) => {
    const trimmed = block.trim()
    if (!trimmed) return <span key={bi} />

    // Heading
    if (trimmed.startsWith('## ')) {
      return (
        <h3 key={bi} style={{ fontSize: '1.1rem', fontWeight: 600, margin: '1rem 0 0.5rem' }}>
          {inlineFormat(trimmed.slice(3))}
        </h3>
      )
    }

    // List block
    if (trimmed.split('\n').every((l) => l.trim().startsWith('- '))) {
      return (
        <ul key={bi} style={{ margin: '0.5rem 0', paddingLeft: '1.5rem' }}>
          {trimmed.split('\n').map((line, li) => (
            <li key={li} style={{ marginBottom: '0.25rem' }}>
              {inlineFormat(line.trim().slice(2))}
            </li>
          ))}
        </ul>
      )
    }

    // Paragraph
    return (
      <p key={bi} style={{ margin: '0.5rem 0', lineHeight: 1.7 }}>
        {inlineFormat(trimmed)}
      </p>
    )
  })
}

function inlineFormat(text: string): (string | JSX.Element)[] {
  const parts: (string | JSX.Element)[] = []
  // Process bold then italic
  const regex = /(\*\*(.+?)\*\*|\*(.+?)\*)/g
  let last = 0
  let match: RegExpExecArray | null
  while ((match = regex.exec(text)) !== null) {
    if (match.index > last) parts.push(text.slice(last, match.index))
    if (match[2]) {
      parts.push(<strong key={match.index}>{match[2]}</strong>)
    } else if (match[3]) {
      parts.push(<em key={match.index}>{match[3]}</em>)
    }
    last = match.index + match[0].length
  }
  if (last < text.length) parts.push(text.slice(last))
  return parts
}

// ─── Styles ─────────────────────────────────────────────────

const S = {
  page: {
    maxWidth: 960,
    margin: '0 auto',
    padding: '2rem 1.5rem',
    fontFamily: 'var(--font-family, system-ui, -apple-system, sans-serif)',
    color: 'var(--color-text, #1a1a2e)',
  } as React.CSSProperties,
  header: {
    marginBottom: '1.5rem',
  } as React.CSSProperties,
  title: {
    fontSize: '1.75rem',
    fontWeight: 700,
    margin: 0,
    color: 'var(--color-text, #1a1a2e)',
  } as React.CSSProperties,
  desc: {
    fontSize: '1rem',
    color: 'var(--color-text-secondary, #64748b)',
    marginTop: '0.5rem',
    lineHeight: 1.6,
  } as React.CSSProperties,
  badges: {
    display: 'flex',
    gap: '0.75rem',
    flexWrap: 'wrap' as const,
    marginBottom: '1.5rem',
  } as React.CSSProperties,
  badge: {
    display: 'inline-flex',
    alignItems: 'center',
    gap: '0.35rem',
    padding: '0.35rem 0.75rem',
    borderRadius: '9999px',
    fontSize: '0.8rem',
    fontWeight: 500,
    background: 'var(--color-bg-secondary, #f1f5f9)',
    color: 'var(--color-text-secondary, #475569)',
  } as React.CSSProperties,
  tabs: {
    display: 'flex',
    gap: 0,
    borderBottom: '2px solid var(--color-border, #e2e8f0)',
    marginBottom: '1.5rem',
  } as React.CSSProperties,
  tab: (active: boolean) =>
    ({
      padding: '0.6rem 1.25rem',
      cursor: 'pointer',
      fontWeight: active ? 600 : 400,
      fontSize: '0.9rem',
      borderBottom: active ? '2px solid var(--color-primary, #6366f1)' : '2px solid transparent',
      marginBottom: '-2px',
      color: active ? 'var(--color-primary, #6366f1)' : 'var(--color-text-secondary, #64748b)',
      background: 'none',
      border: 'none',
      borderBottomWidth: '2px',
      borderBottomStyle: 'solid' as const,
      borderBottomColor: active ? 'var(--color-primary, #6366f1)' : 'transparent',
      transition: 'color 0.15s, border-color 0.15s',
    }) as React.CSSProperties,
  exportBar: {
    display: 'flex',
    gap: '0.5rem',
    marginBottom: '1.5rem',
  } as React.CSSProperties,
  exportBtn: {
    padding: '0.5rem 1rem',
    borderRadius: '0.5rem',
    border: '1px solid var(--color-border, #e2e8f0)',
    background: 'var(--color-bg, #fff)',
    color: 'var(--color-text, #1a1a2e)',
    cursor: 'pointer',
    fontSize: '0.85rem',
    fontWeight: 500,
  } as React.CSSProperties,
  card: {
    background: 'var(--color-bg, #fff)',
    border: '1px solid var(--color-border, #e2e8f0)',
    borderRadius: '0.75rem',
    padding: '1.25rem',
    marginBottom: '1rem',
  } as React.CSSProperties,
  greenCard: {
    background: '#f0fdf4',
    border: '1px solid #bbf7d0',
    borderRadius: '0.75rem',
    padding: '1rem 1.25rem',
    marginBottom: '1rem',
  } as React.CSSProperties,
  amberCard: {
    background: '#fffbeb',
    border: '1px solid #fde68a',
    borderRadius: '0.75rem',
    padding: '1rem 1.25rem',
    marginBottom: '1rem',
  } as React.CSSProperties,
  lessonNav: {
    display: 'flex',
    alignItems: 'center',
    gap: '0.5rem',
    marginBottom: '1.25rem',
    flexWrap: 'wrap' as const,
  } as React.CSSProperties,
  navBtn: (disabled: boolean) =>
    ({
      padding: '0.4rem 0.85rem',
      borderRadius: '0.5rem',
      border: '1px solid var(--color-border, #e2e8f0)',
      background: disabled ? 'var(--color-bg-secondary, #f1f5f9)' : 'var(--color-bg, #fff)',
      color: disabled ? 'var(--color-text-muted, #94a3b8)' : 'var(--color-text, #1a1a2e)',
      cursor: disabled ? 'default' : 'pointer',
      fontSize: '0.85rem',
      fontWeight: 500,
    }) as React.CSSProperties,
  lessonNumBtn: (active: boolean) =>
    ({
      width: 32,
      height: 32,
      borderRadius: '50%',
      border: 'none',
      background: active ? 'var(--color-primary, #6366f1)' : 'var(--color-bg-secondary, #f1f5f9)',
      color: active ? '#fff' : 'var(--color-text, #1a1a2e)',
      cursor: 'pointer',
      fontWeight: active ? 700 : 400,
      fontSize: '0.85rem',
      display: 'inline-flex',
      alignItems: 'center',
      justifyContent: 'center',
    }) as React.CSSProperties,
  table: {
    width: '100%',
    borderCollapse: 'collapse' as const,
    fontSize: '0.9rem',
  } as React.CSSProperties,
  th: {
    textAlign: 'left' as const,
    padding: '0.6rem 0.75rem',
    borderBottom: '2px solid var(--color-border, #e2e8f0)',
    fontWeight: 600,
    color: 'var(--color-text-secondary, #475569)',
    fontSize: '0.8rem',
    textTransform: 'uppercase' as const,
    letterSpacing: '0.03em',
  } as React.CSSProperties,
  td: {
    padding: '0.6rem 0.75rem',
    borderBottom: '1px solid var(--color-border, #e2e8f0)',
  } as React.CSSProperties,
  loading: {
    textAlign: 'center' as const,
    padding: '4rem 0',
    color: 'var(--color-text-secondary, #64748b)',
  } as React.CSSProperties,
  error: {
    textAlign: 'center' as const,
    padding: '4rem 0',
    color: '#ef4444',
  } as React.CSSProperties,
  sectionTitle: {
    fontSize: '1rem',
    fontWeight: 600,
    marginBottom: '0.5rem',
    color: 'var(--color-text, #1a1a2e)',
  } as React.CSSProperties,
  quizBlock: {
    background: 'var(--color-bg-secondary, #f8fafc)',
    border: '1px solid var(--color-border, #e2e8f0)',
    borderRadius: '0.75rem',
    padding: '1rem 1.25rem',
    marginBottom: '0.75rem',
  } as React.CSSProperties,
}

// ─── Component ──────────────────────────────────────────────

export default function LFCoursePage() {
  const { id: courseId } = useParams<{ id: string }>()
  const [course, setCourse] = useState<Course | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [tab, setTab] = useState<TabId>('overview')
  const [lessonIdx, setLessonIdx] = useState(0)

  useEffect(() => {
    if (!courseId) return
    let cancelled = false
    ;(async () => {
      try {
        setLoading(true)
        const token = await getValidToken()
        const res = await fetch(`${API_URL}/learnforge/courses/${courseId}`, {
          headers: token ? { Authorization: `Bearer ${token}` } : {},
        })
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        const data = await res.json()
        if (!cancelled) setCourse(data)
      } catch (e: any) {
        if (!cancelled) setError(e.message || 'Failed to load course')
      } finally {
        if (!cancelled) setLoading(false)
      }
    })()
    return () => {
      cancelled = true
    }
  }, [courseId])

  if (loading) return <div style={S.loading}>Loading course...</div>
  if (error) return <div style={S.error}>Error: {error}</div>
  if (!course) return <div style={S.error}>Course not found</div>

  const lessons = course.lessons || []
  const glossary = course.glossary || []
  const currentLesson = lessons[lessonIdx]

  const heroVideoSrc = course.intro_video_url ? mediaURL(course.intro_video_url) : null

  return (
    <div style={S.page}>
      {/* Hero video — AI-generated cinematic intro */}
      {heroVideoSrc && (
        <div
          style={{
            position: 'relative',
            marginBottom: '1.5rem',
            borderRadius: '0.75rem',
            overflow: 'hidden',
            background: '#000',
            aspectRatio: '16 / 9',
            boxShadow: '0 10px 40px rgba(0,0,0,0.15)',
          }}
        >
          <video
            src={heroVideoSrc}
            controls
            playsInline
            preload="metadata"
            style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
          />
          <div
            style={{
              position: 'absolute',
              top: 12,
              right: 12,
              padding: '0.3rem 0.65rem',
              borderRadius: '9999px',
              fontSize: '0.7rem',
              fontWeight: 600,
              letterSpacing: '0.04em',
              textTransform: 'uppercase',
              background: 'rgba(0, 0, 0, 0.55)',
              color: '#fff',
              backdropFilter: 'blur(8px)',
            }}
          >
            AI Video
          </div>
        </div>
      )}

      {/* Header */}
      <div style={S.header}>
        <h1 style={S.title}>{course.title}</h1>
        <p style={S.desc}>{course.description}</p>
      </div>

      {/* Stats badges */}
      <div style={S.badges}>
        <span style={S.badge}>{course.total_lessons} lessons</span>
        <span style={S.badge}>{course.estimated_duration_minutes} min</span>
        <span style={S.badge}>{course.language || 'Vietnamese'}</span>
        <span style={S.badge}>{glossary.length} glossary terms</span>
        <span
          style={{
            ...S.badge,
            background: 'linear-gradient(90deg, #FF6A00 0%, #C62828 50%, #6A1B9A 100%)',
            color: '#fff',
            fontWeight: 600,
          }}
          title="Course generated end-to-end by Qwen — outline, lessons, quizzes, glossary, summaries, illustrations, audio narration and intro video."
        >
          Powered by Qwen
        </span>
      </div>

      {/* Export buttons */}
      <div style={S.exportBar}>
        <button
          style={S.exportBtn}
          onClick={() => window.open(`${API_URL}/learnforge/export/${courseId}?format=json`)}
        >
          Download JSON
        </button>
        <button
          style={S.exportBtn}
          onClick={() => window.open(`${API_URL}/learnforge/export/${courseId}?format=html`)}
        >
          Download HTML
        </button>
      </div>

      {/* Tab navigation */}
      <div style={S.tabs}>
        {(['overview', 'lessons', 'glossary'] as TabId[]).map((t) => (
          <button key={t} style={S.tab(tab === t)} onClick={() => setTab(t)}>
            {t === 'overview' ? 'Overview' : t === 'lessons' ? 'Lessons' : 'Glossary'}
          </button>
        ))}
      </div>

      {/* Tab content */}
      {tab === 'overview' && <OverviewTab course={course} onGoToLesson={(i) => { setLessonIdx(i); setTab('lessons') }} />}
      {tab === 'lessons' && currentLesson && (
        <LessonsTab
          lessons={lessons}
          lessonIdx={lessonIdx}
          setLessonIdx={setLessonIdx}
        />
      )}
      {tab === 'lessons' && !currentLesson && (
        <div style={S.loading}>No lessons available</div>
      )}
      {tab === 'glossary' && <GlossaryTab glossary={glossary} />}
    </div>
  )
}

// ─── Overview Tab ───────────────────────────────────────────

function OverviewTab({ course, onGoToLesson }: { course: Course; onGoToLesson: (i: number) => void }) {
  return (
    <div>
      {course.overall_summary && (
        <div style={S.card}>
          <h3 style={S.sectionTitle}>Summary</h3>
          <div style={{ lineHeight: 1.7 }}>{renderMarkdown(course.overall_summary)}</div>
        </div>
      )}
      <div style={S.card}>
        <h3 style={S.sectionTitle}>Lessons</h3>
        {(course.lessons || []).map((lesson, i) => (
          <div
            key={i}
            onClick={() => onGoToLesson(i)}
            style={{
              padding: '0.75rem 0',
              borderBottom: i < course.lessons.length - 1 ? '1px solid var(--color-border, #e2e8f0)' : 'none',
              cursor: 'pointer',
            }}
          >
            <div style={{ fontWeight: 600, marginBottom: '0.25rem' }}>
              {lesson.index ?? i + 1}. {lesson.title}
            </div>
            {lesson.objectives && lesson.objectives.length > 0 && (
              <ul style={{ margin: '0.25rem 0 0', paddingLeft: '1.25rem', color: 'var(--color-text-secondary, #64748b)', fontSize: '0.85rem' }}>
                {lesson.objectives.map((obj, oi) => (
                  <li key={oi}>{obj}</li>
                ))}
              </ul>
            )}
          </div>
        ))}
      </div>
    </div>
  )
}

// ─── Lessons Tab ────────────────────────────────────────────

function LessonsTab({
  lessons,
  lessonIdx,
  setLessonIdx,
}: {
  lessons: Lesson[]
  lessonIdx: number
  setLessonIdx: (i: number) => void
}) {
  const lesson = lessons[lessonIdx]
  if (!lesson) return null

  return (
    <div>
      {/* Navigation */}
      <div style={S.lessonNav}>
        <button
          style={S.navBtn(lessonIdx === 0)}
          disabled={lessonIdx === 0}
          onClick={() => setLessonIdx(lessonIdx - 1)}
        >
          Prev
        </button>
        {lessons.map((_, i) => (
          <button
            key={i}
            style={S.lessonNumBtn(i === lessonIdx)}
            onClick={() => setLessonIdx(i)}
          >
            {i + 1}
          </button>
        ))}
        <button
          style={S.navBtn(lessonIdx === lessons.length - 1)}
          disabled={lessonIdx === lessons.length - 1}
          onClick={() => setLessonIdx(lessonIdx + 1)}
        >
          Next
        </button>
      </div>

      {/* Lesson header */}
      <div style={{ marginBottom: '1rem' }}>
        <h2 style={{ fontSize: '1.35rem', fontWeight: 700, margin: 0 }}>
          Lesson {lesson.index ?? lessonIdx + 1}: {lesson.title}
        </h2>
      </div>

      {/* Lesson media hero — illustration + audio shown above lesson content */}
      {(lesson.illustration?.url || lesson.audio_url) && (
        <div
          style={{
            borderRadius: '0.75rem',
            overflow: 'hidden',
            border: '1px solid var(--color-border, #e2e8f0)',
            background: 'var(--color-bg, #fff)',
            marginBottom: '1.25rem',
          }}
        >
          {lesson.illustration?.url && (
            <div style={{ position: 'relative', background: '#0b0f1a', aspectRatio: '16 / 9' }}>
              <img
                src={mediaURL(lesson.illustration.url)}
                alt={lesson.illustration.alt_text || lesson.title}
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
              />
              <div
                style={{
                  position: 'absolute',
                  top: 10,
                  right: 10,
                  padding: '0.25rem 0.6rem',
                  borderRadius: '9999px',
                  fontSize: '0.7rem',
                  fontWeight: 600,
                  letterSpacing: '0.04em',
                  textTransform: 'uppercase',
                  background: 'rgba(0,0,0,0.55)',
                  color: '#fff',
                  backdropFilter: 'blur(8px)',
                }}
              >
                AI Illustration
              </div>
            </div>
          )}
          {lesson.audio_url && (
            <div style={{ padding: '0.75rem 1rem', borderTop: lesson.illustration?.url ? '1px solid var(--color-border, #e2e8f0)' : 'none' }}>
              <div style={{ fontSize: '0.75rem', fontWeight: 600, color: 'var(--color-text-secondary, #64748b)', textTransform: 'uppercase', letterSpacing: '0.04em', marginBottom: '0.35rem' }}>
                Audio narration
              </div>
              <audio controls preload="metadata" style={{ width: '100%' }}>
                <source src={mediaURL(lesson.audio_url)} />
                Your browser does not support the audio element.
              </audio>
            </div>
          )}
        </div>
      )}

      {/* Learning objectives */}
      {lesson.objectives && lesson.objectives.length > 0 && (
        <div style={S.card}>
          <h3 style={S.sectionTitle}>Learning Objectives</h3>
          <ul style={{ margin: 0, paddingLeft: '1.25rem' }}>
            {lesson.objectives.map((obj, i) => (
              <li key={i} style={{ marginBottom: '0.25rem', lineHeight: 1.6 }}>{obj}</li>
            ))}
          </ul>
        </div>
      )}

      {/* Content */}
      {lesson.content && (
        <div style={S.card}>
          {renderMarkdown(lesson.content)}
        </div>
      )}

      {/* Key takeaways */}
      {lesson.key_takeaways && lesson.key_takeaways.length > 0 && (
        <div style={S.greenCard}>
          <h3 style={{ ...S.sectionTitle, color: '#166534' }}>Key Takeaways</h3>
          <ul style={{ margin: 0, paddingLeft: '1.25rem' }}>
            {lesson.key_takeaways.map((t, i) => (
              <li key={i} style={{ marginBottom: '0.25rem', lineHeight: 1.6, color: '#15803d' }}>{t}</li>
            ))}
          </ul>
        </div>
      )}

      {/* Practical tip */}
      {lesson.practical_tip && (
        <div style={S.amberCard}>
          <h3 style={{ ...S.sectionTitle, color: '#92400e' }}>Practical Tip</h3>
          <p style={{ margin: 0, lineHeight: 1.6, color: '#a16207' }}>{lesson.practical_tip}</p>
        </div>
      )}

      {/* Quiz */}
      {lesson.quiz && (
        <QuizSection quiz={lesson.quiz} />
      )}

      {/* Lesson summary */}
      {lesson.summary && (
        <div style={S.card}>
          <h3 style={S.sectionTitle}>Lesson Summary</h3>
          <div style={{ lineHeight: 1.7 }}>{renderMarkdown(lesson.summary)}</div>
        </div>
      )}
    </div>
  )
}

// ─── Quiz Section ───────────────────────────────────────────

function QuizSection({ quiz }: { quiz: Lesson['quiz'] }) {
  const mcqs = quiz.mcq || []
  const tfs = quiz.true_false || []
  const fbs = quiz.fill_blank || []
  if (mcqs.length === 0 && tfs.length === 0 && fbs.length === 0) return null

  return (
    <div style={S.card}>
      <h3 style={S.sectionTitle}>Quiz</h3>

      {/* MCQ */}
      {mcqs.map((q: any, i: number) => (
        <div key={`mcq-${i}`} style={S.quizBlock}>
          <div style={{ fontWeight: 600, marginBottom: '0.5rem' }}>
            Q{i + 1}. {q.question}
          </div>
          {q.options && (
            <ul style={{ margin: '0.25rem 0', paddingLeft: '1.25rem', listStyle: 'upper-alpha' }}>
              {q.options.map((opt: string, oi: number) => (
                <li key={oi} style={{ marginBottom: '0.15rem' }}>{opt}</li>
              ))}
            </ul>
          )}
          <div style={{ fontSize: '0.85rem', marginTop: '0.5rem', color: '#166534' }}>
            <strong>Answer:</strong> {q.answer}
          </div>
          {q.explanation && (
            <div style={{ fontSize: '0.85rem', color: 'var(--color-text-secondary, #64748b)', marginTop: '0.25rem' }}>
              {q.explanation}
            </div>
          )}
        </div>
      ))}

      {/* True/False */}
      {tfs.map((q: any, i: number) => (
        <div key={`tf-${i}`} style={S.quizBlock}>
          <div style={{ fontWeight: 600, marginBottom: '0.5rem' }}>
            True/False: {q.statement || q.question}
          </div>
          <div style={{ fontSize: '0.85rem', color: '#166534' }}>
            <strong>Answer:</strong> {String(q.answer)}
          </div>
          {q.explanation && (
            <div style={{ fontSize: '0.85rem', color: 'var(--color-text-secondary, #64748b)', marginTop: '0.25rem' }}>
              {q.explanation}
            </div>
          )}
        </div>
      ))}

      {/* Fill in the blank */}
      {fbs.map((q: any, i: number) => (
        <div key={`fb-${i}`} style={S.quizBlock}>
          <div style={{ fontWeight: 600, marginBottom: '0.5rem' }}>
            Fill in the blank: {q.sentence || q.question}
          </div>
          <div style={{ fontSize: '0.85rem', color: '#166534' }}>
            <strong>Answer:</strong> {q.answer}
          </div>
        </div>
      ))}
    </div>
  )
}

// ─── Glossary Tab ───────────────────────────────────────────

function GlossaryTab({ glossary }: { glossary: Term[] }) {
  if (glossary.length === 0) {
    return <div style={S.loading}>No glossary terms available</div>
  }

  return (
    <div style={{ overflowX: 'auto' }}>
      <table style={S.table}>
        <thead>
          <tr>
            <th style={S.th}>Tiếng Việt</th>
            <th style={S.th}>English</th>
            <th style={S.th}>Định nghĩa</th>
          </tr>
        </thead>
        <tbody>
          {glossary.map((term, i) => (
            <tr key={i}>
              <td style={{ ...S.td, fontWeight: 600 }}>{term.term}</td>
              <td style={S.td}>{term.term_en}</td>
              <td style={S.td}>{term.definition}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
