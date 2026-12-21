<script setup lang="ts">
import { computed } from 'vue'
import type { XNodeGlobal } from '@/api/xnode'
import { useI18n } from '@/i18n'

const model = defineModel<XNodeGlobal>({ required: true })
const { t } = useI18n()

type WarpConfig = NonNullable<XNodeGlobal['warp']>
const ensureWarp = (): WarpConfig => model.value.warp ?? { enabled: false }
const update = (patch: Partial<WarpConfig>) => {
  model.value = { ...model.value, warp: { ...ensureWarp(), ...patch } }
}

const enabled = computed({
  get: () => model.value.warp?.enabled ?? false,
  set: (value: boolean) => update({ enabled: value }),
})
const endpoint = computed({
  get: () => model.value.warp?.endpoint ?? '',
  set: (value: string) => update({ endpoint: value.trim() }),
})
const publicKey = computed({
  get: () => model.value.warp?.public_key ?? '',
  set: (value: string) => update({ public_key: value.trim() }),
})
const secretKey = computed({
  get: () => model.value.warp?.secret_key ?? '',
  set: (value: string) => update({ secret_key: value.trim() }),
})
const addresses = computed({
  get: () => (model.value.warp?.addresses ?? []).join(', '),
  set: (value: string) => update({ addresses: value.split(',').map(v => v.trim()).filter(Boolean) }),
})
const reserved = computed({
  get: () => (model.value.warp?.reserved ?? []).join(', '),
  set: (value: string) => update({
    reserved: value.split(',').map(v => v.trim()).filter(Boolean).map(v => Number(v)).filter(v => Number.isInteger(v) && v >= 0 && v <= 255),
  }),
})
const mtu = computed({
  get: () => model.value.warp?.mtu ?? 1280,
  set: (value: number) => update({ mtu: Number.isFinite(value) ? value : 1280 }),
})
const healthHost = computed({
  get: () => model.value.warp?.health_host ?? '',
  set: (value: string) => update({ health_host: value.trim() }),
})
</script>

<template>
  <fieldset class="global-group">
    <legend>{{ t('advanced.warp.title') }}</legend>
    <div class="global-fields">
      <UFormField class="col-span-full" :description="t('advanced.warp.hint')">
        <USwitch v-model="enabled" :label="t('advanced.warp.enabled')" />
      </UFormField>
      <template v-if="enabled">
        <UFormField :label="t('advanced.warp.endpoint')"><UInput v-model="endpoint" class="w-full font-mono" /></UFormField>
        <UFormField :label="t('advanced.warp.publicKey')"><UInput v-model="publicKey" class="w-full font-mono" /></UFormField>
        <UFormField :label="t('advanced.warp.secretKey')" :description="t('advanced.warp.secretKeyHint')"><UInput v-model="secretKey" type="password" autocomplete="off" class="w-full font-mono" /></UFormField>
        <UFormField :label="t('advanced.warp.addresses')"><UInput v-model="addresses" class="w-full font-mono" /></UFormField>
        <UFormField :label="t('advanced.warp.reserved')" :description="t('advanced.warp.reservedHint')"><UInput v-model="reserved" class="w-full font-mono" /></UFormField>
        <UFormField :label="t('advanced.warp.mtu')"><UInput v-model.number="mtu" type="number" min="576" max="1500" class="w-full font-mono" /></UFormField>
        <UFormField :label="t('advanced.warp.healthHost')"><UInput v-model="healthHost" class="w-full font-mono" /></UFormField>
      </template>
    </div>
  </fieldset>
</template>
