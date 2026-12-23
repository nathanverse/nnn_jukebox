import { useEffect, useRef, useState, type FormEvent } from 'react'
import { deleteWeek, type Week, type WeekSummary } from './api'
import Field from './Field'

const WORD = 'Delete'

type Props = { week: Week; previous?: WeekSummary; onClose: () => void; onDeleted: () => void }

/**
 * Host only: asks for the word "Delete" before a week is deleted for good.
 * `previous` is the week that becomes current, when the current one is deleted.
 */
function DeleteWeek({ week, previous, onClose, onDeleted }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [typed, setTyped] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    dialog.current?.showModal()
  }, [])

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (typed !== WORD) return
    setBusy(true)
    setError('')
    try {
      await deleteWeek(week.id)
      onDeleted()
    } catch (failure) {
      setError((failure as Error).message)
      setBusy(false)
    }
  }

  const count = week.picks.length
  const songs = count === 0 ? 'It has no songs.' : `Its ${count === 1 ? '1 song goes' : `${count} songs go`} with it.`

  return (
    <dialog ref={dialog} className="confirm" aria-labelledby="delete-week" onClose={onClose}>
      <form onSubmit={submit}>
        <h1 id="delete-week">
          Delete Week {week.number} · {week.title}?
        </h1>
        <p>
          {songs} This cannot be undone.
          {previous && ` Week ${previous.number} · ${previous.title} becomes the current week again.`}
        </p>
        <Field
          label={`Type ${WORD} to confirm`}
          autoFocus
          autoComplete="off"
          autoCapitalize="off"
          spellCheck={false}
          value={typed}
          onChange={(e) => setTyped(e.target.value)}
        />
        {error && <p role="alert">{error}</p>}
        <div className="actions">
          <button className="pill primary" disabled={busy || typed !== WORD}>
            Delete week
          </button>
          <button type="button" className="pill ghost" onClick={() => dialog.current?.close()}>
            Cancel
          </button>
        </div>
      </form>
    </dialog>
  )
}

export default DeleteWeek
