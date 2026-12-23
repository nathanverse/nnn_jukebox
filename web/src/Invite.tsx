import { useState, type FormEvent } from 'react'
import { createInvite } from './api'

const UNITS = { minutes: 1, hours: 60, days: 24 * 60 }

/** Host only: make a one-time invite link. The backend enforces the role. */
function Invite() {
  const [amount, setAmount] = useState('5')
  const [unit, setUnit] = useState<keyof typeof UNITS>('minutes')
  const [invite, setInvite] = useState<{ url: string; expires: string } | null>(null)
  const [copied, setCopied] = useState(false)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    setInvite(null)
    setCopied(false)
    try {
      const { token, expiresAt } = await createInvite(Number(amount) * UNITS[unit])
      setInvite({
        url: `${location.origin}/register#${token}`,
        expires: new Date(expiresAt).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }),
      })
    } catch (failure) {
      setError((failure as Error).message)
    }
    setBusy(false)
  }

  const copy = () => {
    navigator.clipboard.writeText(invite!.url).then(
      () => setCopied(true),
      () => setError('Could not copy. Select the link and copy it yourself.'),
    )
  }

  return (
    <section className="invite">
      <h2>Invite a member</h2>
      <form onSubmit={submit}>
        <div className="expiry">
          <label className="field">
            <span>Link expires after</span>
            <input type="number" min={1} step={1} required value={amount} onChange={(e) => setAmount(e.target.value)} />
          </label>
          <select aria-label="Unit" value={unit} onChange={(e) => setUnit(e.target.value as keyof typeof UNITS)}>
            {Object.keys(UNITS).map((name) => (
              <option key={name}>{name}</option>
            ))}
          </select>
        </div>
        <button className="pill primary" disabled={busy}>
          Create link
        </button>
      </form>
      {invite && (
        <div className="link">
          <code>{invite.url}</code>
          <p>Works once, until {invite.expires}.</p>
          <button className="pill ghost" onClick={copy}>
            {copied ? 'Copied' : 'Copy link'}
          </button>
        </div>
      )}
      {error && <p role="alert">{error}</p>}
    </section>
  )
}

export default Invite
