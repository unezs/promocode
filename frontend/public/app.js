const albums = [
  ['Северный клуб', 'North Club', 2590],
  ['Синий час', 'Blue Hour', 3190],
  ['Форма №3', 'Forma Trio', 2290],
  ['Сирень', 'Lilac', 2890],
  ['Поле эха', 'Echo Field', 3490],
  ['Мотив', 'Motif', 1990]
]

const $ = selector => document.querySelector(selector)
const money = value => value.toLocaleString('ru-RU', {maximumFractionDigits:2}) + ' ₽'
const cart = JSON.parse(localStorage.getItem('cart') || '{}')
const coupon = $('#coupon')
const checkout = $('#checkout')
const user = checkout.elements.userId
user.value = localStorage.getItem('user') || '1'
let percent = 0
let busy = false

function showPage() {
  const page = ['codes','history','stats'].includes(location.hash.slice(1)) ? location.hash : '#shop'
  for (const section of document.querySelectorAll('main section')) section.hidden = '#' + section.id !== page
  for (const link of document.querySelectorAll('nav a')) {
    if (link.hash === page) link.setAttribute('aria-current', 'page')
    else link.removeAttribute('aria-current')
  }
  if (page === '#history') $('#history input').value = user.value
  if (page === '#stats') $('#stats input').value = localStorage.getItem('promoId') || ''
  document.querySelectorAll('.results').forEach(node => node.replaceChildren())
  document.querySelectorAll('.lookup + p').forEach(node => message(node))
  window.scrollTo(0,0)
}
window.onhashchange = showPage
showPage()

async function api(path, body) {
  const response = await fetch(path, body ? {
    method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(body)
  } : {})
  const data = await response.json().catch(() => null)
  if (!response.ok || !data) throw new Error(data?.message || 'Сервис недоступен. Повторите запрос.')
  return data
}

function message(element, text = '', error = false) {
  element.textContent = text
  element.classList.toggle('error', error)
}

function submit(form, output, action) {
  form.onsubmit = async event => {
    event.preventDefault()
    if (busy) return
    const fields = Object.fromEntries(new FormData(form))
    busy = true
    message(output, 'Подождите…')
    document.querySelectorAll('button,input').forEach(node => node.disabled = true)
    try {
      await action(fields)
    } catch (err) {
      message(output, err.message, true)
    } finally {
      busy = false
      document.querySelectorAll('button,input').forEach(node => node.disabled = false)
      renderCart()
    }
  }
}

$('#catalog').innerHTML = albums.map(([title, artist, price], i) => `
  <article>
    <div class="art"><div class="record"><div class="disc"></div><img src="art/${i}.svg" alt=""></div></div>
    <h3>${title}</h3><small>${artist}</small>
    <div class="line"><strong>${money(price)}</strong>
    <button data-add="${i}" aria-label="Добавить «${title}»">+</button></div>
  </article>`).join('')

function subtotal() {
  return Object.keys(cart).reduce((sum, i) => sum + cart[i] * albums[i][2], 0)
}

function renderCart() {
  const count = Object.values(cart).reduce((a,b) => a + b, 0)
  $('#jump').textContent = count ? 'Корзина · ' + count : 'Корзина'
  $('#count').textContent = count || ''
  $('#items').innerHTML = Object.keys(cart).map(i => `
    <div class="line">
      <img src="art/${i}.svg" alt="">
      <div class="name">${albums[i][0]}<br><small>${money(cart[i]*albums[i][2])}</small></div>
      <div class="qty">
        <button data-remove="${i}" aria-label="Убрать «${albums[i][0]}»">−</button>
        ${cart[i]}
        <button data-add="${i}" aria-label="Добавить ещё «${albums[i][0]}»">+</button>
      </div>
    </div>`).join('') || '<p class="muted">Добавьте пластинку из каталога</p>'
  const sum = subtotal()
  $('#discount').textContent = percent ? `Скидка ${percent}% · −${money(sum*percent/100)}` : ''
  $('#total').textContent = money(sum*(100-percent)/100)
  checkout.querySelector('button').disabled = !count
}

$('#jump').onclick = () => $('#cart').scrollIntoView()
$('#shop').onclick = event => {
  const {add, remove} = event.target.dataset
  const i = add ?? remove
  if (busy || i === undefined) return
  cart[i] = (cart[i] || 0) + (add === undefined ? -1 : 1)
  if (!cart[i]) delete cart[i]
  localStorage.setItem('cart', JSON.stringify(cart))
  message($('#order'))
  renderCart()
}
renderCart()

function resetCoupon() {
  percent = 0
  message($('#hint'))
  renderCart()
}
coupon.elements.code.oninput = resetCoupon
submit(coupon, $('#hint'), async ({code}) => {
  percent = 0
  const data = await api('/promo/check?code=' + encodeURIComponent(code.trim()))
  percent = data.discountPercent
  message($('#hint'))
})

submit(checkout, $('#order'), async ({userId}) => {
  const code = coupon.elements.code.value.trim()
  if (code && !percent) throw new Error('Сначала нажмите «Применить» или очистите промокод.')
  const key = JSON.stringify({userId, code, cart})
  let pending = JSON.parse(localStorage.getItem('pendingOrder') || 'null')
  if (pending?.key !== key) {
    pending = {key, orderId:String(Date.now()) + String(Math.floor(Math.random()*1000)).padStart(3,'0')}
    localStorage.setItem('pendingOrder', JSON.stringify(pending))
  }
  const {orderId} = pending
  let discount = 0
  if (code) {
    try {
      const result = await api('/activation/activate', {code, userId, orderId})
      discount = result.discountPercent
      localStorage.setItem('promoId',result.promoId)
    } catch (err) {
      percent = 0
      throw err
    }
  }
  const total = money(subtotal()*(100-discount)/100)
  localStorage.setItem('user', userId)
  localStorage.removeItem('pendingOrder')
  localStorage.removeItem('cart')
  for (const i of Object.keys(cart)) delete cart[i]
  coupon.reset()
  percent = 0
  message($('#hint'))
  message($('#order'), `Заказ №${orderId} оформлен на ${total}. ` +
    (code ? `Скидка ${discount}%. Запись появится в истории через несколько секунд.` : 'Без промокода. В истории активаций не отображается.'))
})

const until = new Date()
until.setDate(until.getDate()+30)
until.setMinutes(until.getMinutes()-until.getTimezoneOffset())
$('#create input[type=datetime-local]').value = until.toISOString().slice(0,16)

submit($('#create'), $('#create p'), async ({code,percent:rate,limit,until}) => {
  const result = await api('/promo/create', {
    code:code.trim(), discountPercent:Number(rate), usageLimit:Number(limit),
    validUntil:new Date(until).toISOString()
  })
  localStorage.setItem('promoId',result.promoId)
  $('#disable input').value = result.promoId
  message($('#create p'), `Промокод ${code.trim()} создан. ID ${result.promoId}.`)
})

submit($('#disable'), $('#disable p'), async ({promoId}) => {
  await api('/promo/disable',{promoId})
  resetCoupon()
  message($('#disable p'), `Промокод №${promoId} отключён.`)
})

function table(container, labels, rows) {
  const table = document.createElement('table')
  for (const [i, values] of [labels,...rows].entries()) {
    const row = table.insertRow()
    for (const value of values) {
      const cell = document.createElement(i === 0 ? 'th' : 'td')
      cell.textContent = value
      row.append(cell)
    }
  }
  container.replaceChildren(table)
}

for (const form of document.querySelectorAll('.lookup')) {
  const page = form.parentElement
  const output = page.querySelector('p')
  const results = page.querySelector('.results')
  form.oninput = () => {
    results.replaceChildren()
    message(output)
  }
  submit(form,output,async fields => {
    results.replaceChildren()
    const data = await api('/activation/' + page.id + '?' + new URLSearchParams(fields))
    message(output)
    if (page.id === 'stats') {
      table(results,['Активации','Уникальные покупатели'],[[data.activationCount,data.uniqueUsers]])
    } else if (data.activations.length) {
      table(results,['Дата','Заказ','ID промокода','Скидка'],data.activations.map(a =>
        [new Date(a.activatedAt).toLocaleString('ru-RU'),a.orderId,a.promoId,a.discountPercent+'%']))
    } else {
      message(output,'У этого покупателя пока нет активаций.')
    }
  })
}
