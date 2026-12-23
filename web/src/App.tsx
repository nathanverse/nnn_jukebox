import { useCallback, useEffect, useState } from 'react'
import { currentMember, signOut, type Member } from './api'
import Home from './Home'
import Login from './Login'
import Register from './Register'

// Three pages, chosen by path. Cloudflare Pages serves index.html for them all.
function App() {
  const [path, setPath] = useState(location.pathname)
  // undefined while the saved session is being checked.
  const [member, setMember] = useState<Member | null | undefined>(undefined)
  const [offline, setOffline] = useState('')

  const go = useCallback((to: string) => {
    history.replaceState(null, '', to)
    setPath(to)
  }, [])

  const load = useCallback(() => {
    currentMember().then(setMember, (error: Error) => setOffline(error.message))
  }, [])

  useEffect(load, [load])

  const signedIn = (next: Member) => {
    setMember(next)
    setOffline('')
    go('/')
  }

  const logOut = () => {
    signOut()
    setMember(null)
    go('/login')
  }

  if (path === '/register') return <Register onSignedIn={signedIn} onLogIn={() => go('/login')} />
  if (offline) {
    return (
      <main className="card">
        <p role="alert">{offline}</p>
        <button
          className="pill ghost"
          onClick={() => {
            setOffline('')
            load()
          }}
        >
          Retry
        </button>
      </main>
    )
  }
  if (member === undefined) return null
  if (member === null) return <Login onSignedIn={signedIn} />
  return <Home member={member} onLogOut={logOut} />
}

export default App
