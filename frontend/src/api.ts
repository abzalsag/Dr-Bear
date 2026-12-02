export type Doctor = {
  id: number
  name: string
  specialty: string
  clinic: string
  initials: string
  price: number
  rating: string
  bio: string
}

export type Visit = {
  id: number
  doctor_id: number
  starts_at: string
  status: 'confirmed' | 'cancelled'
  name: string
  specialty: string
  clinic: string
}

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch('/api' + path, {
    ...init,
    headers: { Accept: 'application/json', ...(init?.body ? { 'Content-Type': 'application/json' } : {}) },
  })
  if (!response.ok) {
    const body = await response.json().catch(() => null)
    throw new Error(body?.error || 'The server is unavailable. Try again.')
  }
  return response.json() as Promise<T>
}

export const dateLabel = new Intl.DateTimeFormat('en-GB', {
  timeZone: 'Asia/Almaty', weekday: 'short', month: 'short', day: 'numeric',
})
export const timeLabel = new Intl.DateTimeFormat('en-GB', {
  timeZone: 'Asia/Almaty', hour: '2-digit', minute: '2-digit', hour12: false,
})
export const money = (price: number) => new Intl.NumberFormat('en-KZ').format(price) + ' ₸'
