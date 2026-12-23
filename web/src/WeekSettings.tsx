import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { editWeek, listWeeks, startWeek, type WeekSummary } from './api'
import Field from './Field'

/** Host only: start a new week, or edit the current one. The backend enforces the role. */
function WeekSettings() {
  const [current, setCurrent] = useState<WeekSummary | null>()
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [starting, setStarting] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const load = useCallback(
    () =>
      listWeeks().then(
        ({ weeks }) => {
          setCurrent(weeks[0] ?? null)
          setTitle(weeks[0]?.title ?? '')
          setDescription(weeks[0]?.description ?? '')
          setStarting(!weeks.length)
        },
        (failure: Error) => setError(failure.message),
      ),
    [],
  )

  useEffect(() => {
    void load()
  }, [load])

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await (starting ? startWeek : editWeek)(title, description)
      await load()
      setMessage(starting ? 'The new week has started.' : 'Saved.')
    } catch (failure) {
      setError((failure as Error).message)
    }
    setBusy(false)
  }

  const startNew = (on: boolean) => {
    setStarting(on)
    setMessage('')
    setTitle(on ? '' : (current?.title ?? ''))
    setDescription(on ? '' : (current?.description ?? ''))
  }

  return (
    <section className="panel">
      <h2>{starting ? 'Start a new week' : 'This week'}</h2>
      {current !== undefined && (
        <form onSubmit={submit}>
          <Field label="Title" maxLength={80} value={title} onChange={(e) => setTitle(e.target.value)} />
          <label className="field">
            <span>Description (optional)</span>
            <textarea maxLength={500} rows={3} value={description} onChange={(e) => setDescription(e.target.value)} />
          </label>
          <button className="pill primary" disabled={busy}>
            {starting ? 'Start week' : 'Save changes'}
          </button>
        </form>
      )}
      {current && (
        <button className="pill ghost" onClick={() => startNew(!starting)}>
          {starting ? 'Cancel' : 'Start a new week'}
        </button>
      )}
      {message && <p role="status">{message}</p>}
      {error && <p role="alert">{error}</p>}
    </section>
  )
}

export default WeekSettings
