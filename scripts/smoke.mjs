import assert from 'node:assert/strict'

const origin = process.env.DRBEAR_URL ?? 'http://localhost:8080'
function browser() {
  let cookie = ''
  return async (path, method = 'GET', body) => {
    const headers = { Origin: new URL(origin).origin }
    if (cookie) headers.Cookie = cookie
    if (body) headers['Content-Type'] = 'application/json'
    const response = await fetch(origin + '/api' + path, { method, headers, body: body && JSON.stringify(body) })
    const issued = response.headers.get('set-cookie')
    if (issued) cookie = issued.split(';')[0]
    return { status: response.status, body: await response.json() }
  }
}
const patient = browser()
const other = browser()
const health = await patient('/health')
assert.equal(health.status, 200)
assert.equal(health.body.postgres, 'available')
assert.equal(health.body.redis, 'available')
assert.equal((await patient('/visits')).status, 200)
assert.equal((await other('/visits')).status, 200)
const { body: doctors } = await patient('/doctors')
assert.ok(doctors.length)
const doctor_id = doctors[0].id
const { body: slots } = await patient('/doctors/' + doctor_id + '/slots')
assert.ok(slots.length >= 2)
const requested = { doctor_id, starts_at: slots[0] }
const attempts = await Promise.all([patient('/visits', 'POST', requested), other('/visits', 'POST', requested)])
assert.deepEqual(attempts.map(x => x.status).sort(), [201, 409])
const winningIndex = attempts.findIndex(x => x.status === 201)
const mine = winningIndex === 0 ? patient : other
const theirs = winningIndex === 0 ? other : patient
const visit = attempts[winningIndex].body
try {
  assert.equal((await theirs('/visits/' + visit.id, 'DELETE')).status, 404)
  assert.equal((await mine('/visits/' + visit.id, 'PATCH', { starts_at: slots[1] })).status, 200)
  const visits = (await mine('/visits')).body
  assert.equal(Date.parse(visits.find(x => x.id === visit.id).starts_at), Date.parse(slots[1]))
  assert.equal((await mine('/visits/' + visit.id, 'DELETE')).status, 200)
  assert.equal((await mine('/visits/' + visit.id, 'DELETE')).status, 200)
  const available = (await mine('/doctors/' + doctor_id + '/slots')).body.map(Date.parse)
  assert.ok(available.includes(Date.parse(slots[0])) && available.includes(Date.parse(slots[1])))
  console.log('Health, unique booking, session isolation, rescheduling, cancellation, and slot release passed.')
} finally {
  await mine('/visits/' + visit.id, 'DELETE')
}
