import { useEffect, useState, type FormEvent } from 'react'
import { ApiError, checkInvite, register, type Member } from './api'
import Field from './Field'

type Props = { onSignedIn: (member: Member) => void; onLogIn: () => void }

function Register({ onSignedIn, onLogIn }: Props) {
  // The token is in the fragment, which browsers never send to a server.
  const [token] = useState(() => location.hash.slice(1))
  const [link, setLink] = useState<'checking' | 'open' | 'refused'>('checking')
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    checkInvite(token).then(
      () => setLink('open'),
      (failure: Error) => {
        setError(failure.message)
        setLink('refused')
      },
    )
  }, [token])

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      onSignedIn(await register(token, username, password, displayName))
    } catch (failure) {
      setError((failure as Error).message)
      // The link can expire while the form is open.
      if (failure instanceof ApiError && failure.status === 410) setLink('refused')
      setBusy(false)
    }
  }

  return (
    <main className="card">
      <h1>Join the jukebox</h1>
      {link === 'checking' && <p>Checking your invite…</p>}
      {link === 'refused' && (
        <>
          <p role="alert">{error}</p>
          <button className="pill ghost" onClick={onLogIn}>
            Log in instead
          </button>
        </>
      )}
      {link === 'open' && (
        <form onSubmit={submit}>
          <Field label="Username" autoComplete="username" value={username} onChange={(e) => setUsername(e.target.value)} />
          <Field label="Display name" autoComplete="nickname" value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
          <Field
            label="Password"
            type="password"
            autoComplete="new-password"
            minLength={8}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          {error && <p role="alert">{error}</p>}
          <button className="pill primary" disabled={busy}>
            Create account
          </button>
        </form>
      )}
    </main>
  )
}

export default Register
