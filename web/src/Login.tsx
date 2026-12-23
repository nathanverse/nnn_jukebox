import { useState, type FormEvent } from 'react'
import { logIn, type Member } from './api'
import Field from './Field'

function Login({ onSignedIn }: { onSignedIn: (member: Member) => void }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      onSignedIn(await logIn(username, password))
    } catch (failure) {
      setError((failure as Error).message)
      setBusy(false)
    }
  }

  return (
    <main className="card">
      <h1>Log in</h1>
      <form onSubmit={submit}>
        <Field label="Username" autoComplete="username" value={username} onChange={(e) => setUsername(e.target.value)} />
        <Field
          label="Password"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        {error && <p role="alert">{error}</p>}
        <button className="pill primary" disabled={busy}>
          Log in
        </button>
      </form>
    </main>
  )
}

export default Login
