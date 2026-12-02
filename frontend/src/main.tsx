import { createRoot } from 'react-dom/client'
import { useCallback, useEffect, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { api, dateLabel, timeLabel, money } from './api'
import type { Doctor, Visit } from './api'
import glyphs from './icons.json'
import './styles.css'

type Glyph = keyof typeof glyphs
type Page = 'home' | 'explore' | 'visits' | 'saved'
const nav: [Page, Glyph, string][] = [
  ['home','home','Home'], ['explore','search','Find care'], ['visits','calendar','My visits'], ['saved','heart','Saved'],
]
const specialties: [string, Glyph][] = [['General practice','stethoscope'],['Cardiology','activity'],['Pediatrics','heart']]
function Icon({ name, size = 22 }: { name: Glyph; size?: number }) {
  return <svg aria-hidden="true" width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" dangerouslySetInnerHTML={{ __html: glyphs[name] }} />
}
function initials(doctor: Doctor) {
  return <span className={'avatar avatar-' + doctor.id} aria-hidden="true">{doctor.initials}</span>
}
function Modal({ title, close, children }: { title: string; close: () => void; children: ReactNode }) {
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const element = dialog.current
    element?.showModal()
    return () => { element?.close() }
  }, [])
  return <dialog ref={dialog} onCancel={(event) => { event.preventDefault(); close() }} aria-labelledby="dialog-title">
    <div className="modal-heading"><h2 id="dialog-title">{title}</h2><button className="close" aria-label="Close dialog" onClick={close}>×</button></div>
    {children}
  </dialog>
}

function Booking({ doctor, existing, close, complete }: { doctor: Doctor; existing?: Visit; close: () => void; complete: (message: string) => void }) {
  const [slots, setSlots] = useState<string[]>([])
  const [day, setDay] = useState('')
  const [choice, setChoice] = useState('')
  const [review, setReview] = useState(false)
  const [loading, setLoading] = useState(true)
  const [waiting, setWaiting] = useState(false)
  const [error, setError] = useState('')
  const busy = useRef(false)
  const refresh = useCallback(async (signal?: AbortSignal) => {
    setLoading(true)
    try {
      const times = await api<string[]>('/doctors/' + doctor.id + '/slots', { signal })
      setSlots(times)
      setChoice('')
      if (times[0]) setDay(dateLabel.format(new Date(times[0])))
    } catch (error) { if (!signal?.aborted) setError((error as Error).message) }
    finally { if (!signal?.aborted) setLoading(false) }
  }, [doctor.id])
  useEffect(() => {
    const controller = new AbortController()
    void refresh(controller.signal)
    return () => controller.abort()
  }, [refresh])
  const dates = [...new Set(slots.map(slot => dateLabel.format(new Date(slot))))]
  const selected = new Date(choice)
  async function save() {
    if (busy.current || !choice) return
    busy.current = true
    setWaiting(true)
    setError('')
    try {
      await api(existing ? '/visits/' + existing.id : '/visits', {
        method: existing ? 'PATCH' : 'POST',
        body: JSON.stringify({ doctor_id: doctor.id, starts_at: choice }),
      })
      complete(existing ? 'Your visit was rescheduled.' : 'Your appointment is confirmed.')
    } catch (error) {
      setError((error as Error).message)
      setReview(false)
      await refresh()
    } finally { busy.current = false; setWaiting(false) }
  }
  return <Modal title={review ? 'Review your appointment' : existing ? 'Reschedule your visit' : 'Book an appointment'} close={() => { if (!busy.current) close() }}>
    <div className="booking-doctor">{initials(doctor)}<div><strong>{doctor.name}</strong><small>{doctor.specialty} · {doctor.clinic}</small></div></div>
    {error && <p className="error" role="alert">{error}</p>}
    {review ? <>
      <dl className="summary"><div><dt>Date and time</dt><dd>{dateLabel.format(selected)} · {timeLabel.format(selected)}</dd></div><div><dt>Visit type</dt><dd>In person</dd></div><div><dt>Pay at the clinic</dt><dd>{money(doctor.price)}</dd></div></dl>
      <div className="actions"><button className="secondary" disabled={waiting} onClick={() => setReview(false)}>Change time</button><button className="primary" disabled={waiting} onClick={() => void save()}>{waiting ? 'Saving…' : 'Confirm appointment'}</button></div>
    </> : <>
      <h3>Choose a date <small>Almaty time</small></h3>
      {loading ? <p role="status">Loading appointment times…</p> : dates.length ? <>
        <div className="slots">{dates.map(date => <button key={date} className="chip" aria-pressed={day === date} onClick={() => { setDay(date); setChoice('') }}>{date}</button>)}</div>
        <h3>Choose a time</h3>
        <div className="slots">{slots.filter(slot => dateLabel.format(new Date(slot)) === day).map(slot => <button key={slot} className="chip" aria-pressed={choice === slot} onClick={() => setChoice(slot)}>{timeLabel.format(new Date(slot))}</button>)}</div>
      </> : <p>No times available. <button className="link" onClick={() => void refresh()}>Refresh times</button></p>}
      <div className="actions"><button className="primary" disabled={!choice || loading} onClick={() => setReview(true)}>Review appointment <Icon name="right" size={16}/></button></div>
    </>}
  </Modal>
}

function App() {
  const [page, setPage] = useState<Page>('home')
  const [doctors, setDoctors] = useState<Doctor[]>([])
  const [visits, setVisits] = useState<Visit[]>([])
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState('')
  const [saved, setSaved] = useState<number[]>(() => {
    try { const stored: unknown = JSON.parse(localStorage.getItem('drbear-saved') ?? '[]'); return Array.isArray(stored) ? stored.filter(value => typeof value === 'number') : [] } catch { return [] }
  })
  const [profile, setProfile] = useState<Doctor>()
  const [booking, setBooking] = useState<{ doctor: Doctor; existing?: Visit }>()
  const [cancel, setCancel] = useState<Visit>()
  const [cancelling, setCancelling] = useState(false)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [cancelError, setCancelError] = useState('')
  const cancelPending = useRef(false)

  const loadVisits = useCallback(async () => { setVisits(await api<Visit[]>('/visits')) }, [])
  const reload = useCallback(async () => {
    setError('')
    try { await Promise.all([api<Doctor[]>('/doctors').then(setDoctors), loadVisits()]) }
    catch (error) { setError((error as Error).message) }
  }, [loadVisits])
  useEffect(() => {
    let stopped = false
    void api<Doctor[]>('/doctors').then(rows => { if (!stopped) setDoctors(rows) }).catch(error => { if (!stopped) setError(error.message) })
    return () => { stopped = true }
  }, [])
  useEffect(() => {
    let socket: WebSocket | undefined
    let timer: number | undefined
    let stopped = false
    let delay = 1000
    async function connect() {
      try { await loadVisits() } catch (error) { if (!stopped) setError((error as Error).message) }
      if (stopped) return
      const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
      socket = new WebSocket(protocol + '//' + location.host + '/api/events')
      socket.onmessage = () => { delay = 1000; void loadVisits().catch(() => undefined) }
      socket.onclose = () => { if (!stopped) { timer = window.setTimeout(connect, delay); delay = Math.min(delay * 2, 30000) } }
    }
    void connect()
    return () => { stopped = true; clearTimeout(timer); socket?.close() }
  }, [loadVisits])
  useEffect(() => { try { localStorage.setItem('drbear-saved', JSON.stringify(saved)) } catch { /* Browsing may disable storage. */ } }, [saved])

  const next = visits.filter(visit => visit.status === 'confirmed' && new Date(visit.starts_at) > new Date())
  const shown = doctors.filter(doctor => (page !== 'saved' || saved.includes(doctor.id)) &&
    (page !== 'explore' || ((!filter || doctor.specialty === filter) && [doctor.name, doctor.specialty, doctor.clinic].some(text => text.toLowerCase().includes(query.toLowerCase().trim())))))
  function go(target: Page) {
    setPage(target)
    window.scrollTo({ top: 0, behavior: 'instant' })
  }
  function explore(specialty = '') { setQuery(''); setFilter(specialty); go('explore') }
  function favorite(id: number) { setSaved(values => values.includes(id) ? values.filter(value => value !== id) : [...values, id]) }
  function complete(message: string) {
    setBooking(undefined)
    setCancel(undefined)
    setNotice(message)
    go('visits')
    void loadVisits().catch(error => setError(error.message))
  }
  async function confirmCancel() {
    if (!cancel || cancelPending.current) return
    cancelPending.current = true
    setCancelling(true)
    setCancelError('')
    try { await api('/visits/' + cancel.id, { method: 'DELETE' }); complete('Your appointment was canceled.') }
    catch (error) { setCancelError((error as Error).message) }
    finally { cancelPending.current = false; setCancelling(false) }
  }
  return <>
    <header className="top"><div className="top-inner">
      <button className="brand" onClick={() => go('home')}><span className="brand-icon"><Icon name="paw" size={20}/></span>Dr. Bear</button>
      <nav aria-label="Main navigation">{nav.map(([key, icon, label]) => <button key={key} onClick={() => go(key)} aria-current={page === key ? 'page' : undefined}><Icon name={icon} size={19}/>{label}</button>)}</nav>
      <span className="location"><Icon name="pin" size={17}/> Almaty</span>
    </div></header>
    <main>
      {notice && <div className="notice" role="status"><Icon name="check" size={18}/>{notice}<button className="close" onClick={() => setNotice('')} aria-label="Dismiss message">×</button></div>}
      {error && <div className="error" role="alert">{error} <button className="link" onClick={() => void reload()}>Retry</button></div>}
      {page === 'home' && <>
        <section className="hero"><div><span className="hero-label"><Icon name="heart" size={17}/> Care in Almaty</span><h1>Care that<br/>feels closer.</h1><p>Find a doctor you trust and book your next visit in minutes.</p><button className="hero-button" onClick={() => explore()}>Find a doctor <Icon name="right" size={18}/></button></div><img src="/bear.svg" alt="Dr. Bear, a teddy bear wearing a doctor's coat"/></section>
        <section className="section"><div className="section-title"><h2>Explore specialties</h2><button className="link" onClick={() => explore()}>See all <Icon name="right" size={17}/></button></div>
          <div className="specialties">{specialties.map(([label, icon]) => <button key={label} className="specialty" onClick={() => explore(label)}><span className="badge"><Icon name={icon}/></span><strong>{label}</strong><Icon name="right" size={16}/></button>)}</div></section>
        {next[0] && <section className="section upcoming"><div className="badge"><Icon name="calendarcheck"/></div><div><strong>Next appointment</strong><p>{next[0].name} · {dateLabel.format(new Date(next[0].starts_at))} at {timeLabel.format(new Date(next[0].starts_at))}</p></div><button className="secondary" onClick={() => go('visits')}>View visit</button></section>}
      </>}
      {page === 'explore' && <section className="section find"><h1>Find your specialist</h1><p>Search doctors and specialties at Dr. Bear Clinic.</p>
        <label className="search"><Icon name="search"/><input value={query} onChange={event => setQuery(event.target.value)} placeholder="Search by doctor or specialty" aria-label="Search doctors"/></label>
        <div className="slots">{['', ...specialties.map(([name]) => name)].map(name => <button className="chip" key={name} aria-pressed={filter === name} onClick={() => setFilter(name)}>{name || 'All specialties'}</button>)}</div></section>}
      {(page === 'home' || page === 'explore' || page === 'saved') && <section className="section">
        <div className="section-title">{page === 'home' ? <h2>Meet your doctors</h2> : page === 'saved' ? <h1>Saved doctors</h1> : <h2>Doctors</h2>}{page === 'home' && <button className="link" onClick={() => explore()}>Browse doctors <Icon name="right" size={17}/></button>}</div>
        {!shown.length && <p>{page === 'saved' ? 'Save doctors by tapping the heart on their profile.' : 'No doctors match this search.'}</p>}
        <div className="doctor-grid">{shown.map(doctor => <article key={doctor.id} className="doctor"><div className="doctor-top">{initials(doctor)}<button className={'favorite ' + (saved.includes(doctor.id) ? 'selected' : '')} onClick={() => favorite(doctor.id)} aria-label={'Save ' + doctor.name} aria-pressed={saved.includes(doctor.id)}><Icon name="heart" size={19}/></button></div>
          <h3>{doctor.name}</h3><p>{doctor.specialty}</p><div className="doctor-meta"><span><Icon name="star" size={15}/> {doctor.rating}</span><strong>{money(doctor.price)}</strong></div>
          <button className="secondary" onClick={() => setProfile(doctor)}>View doctor <Icon name="right" size={16}/></button></article>)}</div>
      </section>}
      {page === 'visits' && <section className="section"><h1>My visits</h1><p>Manage upcoming appointments and see your visit history.</p>
        {!visits.length && <div className="empty"><span className="badge"><Icon name="calendar"/></span><h2>No appointments yet</h2><button className="primary" onClick={() => explore()}>Find a doctor</button></div>}
        {visits.map(visit => <article className="visit" key={visit.id}><div className="badge"><Icon name="calendar"/></div><div><span className={'status ' + visit.status}>{visit.status === 'cancelled' ? 'Canceled' : new Date(visit.starts_at) <= new Date() ? 'Past visit' : 'Confirmed'}</span><h3>{visit.name}</h3><p>{dateLabel.format(new Date(visit.starts_at))} · {timeLabel.format(new Date(visit.starts_at))} · {visit.clinic}</p></div>
          {next.includes(visit) && <div className="visit-actions"><button className="secondary" onClick={() => { const doctor = doctors.find(d => d.id === visit.doctor_id); if (doctor) setBooking({ doctor, existing: visit }); else setError('Doctor details are unavailable. Please retry.') }}>Reschedule</button><button className="danger" onClick={() => { setCancelError(''); setCancel(visit) }}>Cancel visit</button></div>}</article>)}
      </section>}
    </main>
    {profile && <Modal title={profile.name} close={() => setProfile(undefined)}><div className="booking-doctor">{initials(profile)}<div><strong>{profile.specialty}</strong><small>{profile.clinic} · ★ {profile.rating}</small></div></div><p>{profile.bio}</p><p><strong>{money(profile.price)}</strong> · In-person consultation</p><div className="actions"><button className="primary" onClick={() => { setBooking({ doctor: profile }); setProfile(undefined) }}>Book appointment <Icon name="right" size={16}/></button></div></Modal>}
    {booking && <Booking doctor={booking.doctor} existing={booking.existing} close={() => setBooking(undefined)} complete={complete}/>}
    {cancel && <Modal title="Cancel this appointment?" close={() => { if (!cancelPending.current) setCancel(undefined) }}><p>{cancel.name} · {dateLabel.format(new Date(cancel.starts_at))} at {timeLabel.format(new Date(cancel.starts_at))}</p>{cancelError && <p className="error" role="alert">{cancelError}</p>}<div className="actions"><button className="secondary" disabled={cancelling} onClick={() => setCancel(undefined)}>Keep appointment</button><button className="danger solid" disabled={cancelling} onClick={() => void confirmCancel()}>{cancelling ? 'Canceling…' : 'Confirm cancellation'}</button></div></Modal>}
  </>
}
createRoot(document.getElementById('root')!).render(<App />)
