import { useCallback, useEffect, useState } from 'react'
import { currentMember, signOut, type Member } from './api'
import HostSettings from './HostSettings'
import Jukebox from './Jukebox'
import Login from './Login'
import { disconnect } from './playback'
import Register from './Register'
import Releases from './Releases'
import SpotifyCallback from './SpotifyCallback'

// The pages are chosen by path. Cloudflare Pages serves index.html for them all.
function App() {
  const [path, setPath] = useState(location.pathname)
  // undefined while the saved session is being checked.
  const [member, setMember] = useState<Member | null | undefined>(undefined)
  const [offline, setOffline] = useState('')

  const go = useCallback((to: string) => {
    history.replaceState(null, '', to)
    setPath(to.split('?')[0])
  }, [])

  const load = useCallback(() => {
    currentMember().then(setMember, (error: Error) => setOffline(error.message))
  }, [])

  useEffect(load, [load])

  const host = useCallback(() => go('/host'), [go])

  const signedIn = (next: Member) => {
    setMember(next)
    setOffline('')
    // Stay on the Spotify callback, so a host who had to log in can finish.
    go(path === '/spotify/callback' ? path + location.search : '/')
  }

  const logOut = () => {
    disconnect()
    signOut()
    setMember(null)
    go('/login')
  }

  if (path === '/releases') return <Releases />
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
  if (path === '/spotify/callback') return <SpotifyCallback onDone={host} />
  if (path === '/host' && member.role === 'host') return <HostSettings onBack={() => go('/')} />
  return <Jukebox member={member} onHost={host} onLogOut={logOut} />
}

export default App
