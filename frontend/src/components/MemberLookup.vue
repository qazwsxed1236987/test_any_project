<script setup>
// 結帳時用手機號碼查會員,還不是會員就當場加入。v-model 是查到的會員,沒有就是 null。
import { ref } from 'vue'
import { api } from '../api.js'
import { notify, useBusy } from '../ui.js'

const member = defineModel({ type: Object })
const phone = ref('')
const name = ref('')
const joining = ref(false) // 查不到這支號碼,顯示加入會員的表單
const { busy, run } = useBusy()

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
    const joined = await api.joinMember({ phone: phone.value, name: name.value })
    notify(`${joined.name} 已加入會員`)
    member.value = joined
  })
}
</script>

<template>
  <!-- autocomplete 關掉,平板才不會記住客人的號碼 -->
  <form class="field" @submit.prevent="find">
    <label for="member-phone">會員手機號碼(選填)</label>
    <div class="input-row">
      <input id="member-phone" v-model="phone" type="tel" inputmode="numeric" autocomplete="off" placeholder="09 開頭的 10 個數字" @input="joining = false" />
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
    <button class="primary" :disabled="busy">已告知客人,加入會員</button>
  </form>
</template>
