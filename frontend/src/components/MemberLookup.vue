<script setup>
// 結帳時用手機號碼查會員,還不是會員就當場加入。v-model 是查到的會員,沒有就是 null。
import { computed, ref } from 'vue'
import { api } from '../api.js'
import { notify, useBusy } from '../ui.js'

const member = defineModel({ type: Object })
const phone = ref('')
const name = ref('')
const joining = ref(false) // 查不到這支號碼,顯示加入會員的表單
const { busy, run } = useBusy()

// 還沒做完的步驟,收款前用來提醒店員;空字串代表沒有。
// 查過號碼、客人不加入時不用提醒,可以直接收款
const unfinished = computed(() => {
  if (joining.value) return name.value.trim() ? '還沒加入會員。請先按「加入會員」,或按「不加入」再收款' : ''
  return phone.value.trim() ? '手機號碼還沒查詢。請先按「查詢」,或清掉號碼再收款' : ''
})
defineExpose({ unfinished }) // 讓結帳畫面讀得到

function find() {
  run(async () => {
    try {
      member.value = await api.findMember(phone.value)
    } catch (e) {
      if (e.status !== 404) throw e
      joining.value = true
    }
  })
}

function join() {
  run(async () => {
    try {
      const joined = await api.joinMember({ phone: phone.value, name: name.value })
      notify(`${joined.name} 已加入會員`)
      member.value = joined
    } catch (e) {
      if (e.status !== 409) throw e
      // 剛才其實已經加入(例如網路斷了一下),或別台裝置先加入了
      member.value = await api.findMember(phone.value)
      notify('這支號碼已經是會員,請核對稱呼')
    }
  })
}

function skip() {
  phone.value = name.value = ''
  joining.value = false
}
</script>

<template>
  <!-- autocomplete 關掉,平板才不會記住客人的號碼 -->
  <form class="field" @submit.prevent="find">
    <label for="member-phone">會員手機號碼(選填)</label>
    <div class="input-row">
      <input id="member-phone" v-model="phone" type="tel" inputmode="numeric" autocomplete="off" placeholder="09 開頭的 10 個數字" :readonly="busy" @input="joining = false" />
      <button :disabled="busy || !phone">查詢</button>
    </div>
  </form>

  <form v-if="joining" class="notice" @submit.prevent="join">
    <strong>這支號碼還不是會員</strong>
    <!-- 收個資前要告知的事項,依據見 knowledge/loyalty-facts.md -->
    <p>
      要加入的話,請先告訴客人:本店會記下手機號碼、稱呼和集點紀錄,只用來在本店集點和折抵,不會提供給別人,保留到您要求刪除為止。
      您可以隨時請店長查詢、更正或刪除。不提供也沒關係,只是不能集點。
    </p>
    <label class="field">稱呼<input v-model="name" maxlength="20" autocomplete="off" placeholder="例如:王小姐" required /></label>
    <div class="row">
      <button class="primary" :disabled="busy">已告知客人,加入會員</button>
      <button type="button" :disabled="busy" @click="skip">不加入</button>
    </div>
  </form>
</template>
