<template>
  <dialog ref="dialog" aria-labelledby="cost-decision-title" @cancel.prevent="emit('decide', null)" @keydown.stop>
    <h3 id="cost-decision-title">核对 {{ sku }} 的成本价</h3>
    <p>永箔当前成本 <strong>{{ price(local) }}</strong>，聚水潭当前成本 <strong>{{ price(erp) }}</strong>。</p>
    <p v-if="target !== erp">采用 {{ price(target) }} 后，聚水潭将从 {{ price(erp) }} 更新为 {{ price(target) }}。</p>
    <div class="choices">
      <button type="button" autofocus @click="emit('decide', null)">取消</button>
      <button v-if="offerErp && erp !== null && erp !== target" type="button" @click="emit('decide', erp)">采用聚水潭价 {{ price(erp) }}，更新永箔</button>
      <button type="button" @click="emit('decide', target)">{{ target === erp ? '采用聚水潭价' : (target === local ? '采用永箔价' : '采用修改价') }} {{ price(target) }}，{{ target === erp ? '更新永箔' : '同步到聚水潭' }}</button>
    </div>
  </dialog>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
defineProps<{ sku: string; local: number | null; erp: number | null; target: number; offerErp: boolean }>();
const emit = defineEmits<{ decide: [price: number | null] }>();
const dialog = ref<HTMLDialogElement>();
const format = new Intl.NumberFormat('zh-CN', {minimumFractionDigits: 2, maximumFractionDigits: 4});
const price = (value: number | null) => value === null ? '未填写' : '¥' + format.format(value);
onMounted(() => dialog.value?.showModal());
</script>

<style scoped>
dialog { max-width: min(34rem, 90vw); padding: 1.25rem; border: 1px solid rgb(var(--yb-border)); border-radius: 12px; background: rgb(var(--yb-surface)); color: inherit; }
dialog::backdrop { background: rgb(var(--yb-overlay-night) / .42); }
h3 { margin: 0 0 .75rem; }
.choices { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: .5rem; margin-top: 1rem; }
button { padding: .55rem .8rem; cursor: pointer; }
</style>
