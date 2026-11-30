<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { assetWorkbenchApi, type AssetWorkbenchProfile, type PersonnelSuggestion } from '@aw/shared/api/assetWorkbenchApi'
import { useRoutePageCopy } from '@aw/app/useRoutePageCopy'
import { usePageRequest } from '@aw/shared/composables/usePageRequest'
import { usePersonnelSuggestions } from '@aw/shared/composables/usePersonnelSuggestions'
import { maskPhone } from '@aw/shared/format/pii'
import { chipClass, profileStatusMeta, workerTypeMeta } from '@aw/shared/format/status'
import { cityOptions, provinceOptions } from '@aw/shared/profile/chinaRegions'
import { validateClientProfile, validateProfileIdentity } from '@aw/shared/profile/clientProfileValidation'

const parttimeGrades = ['J1', 'J2', 'J3']
const fulltimeGrades = ['P1', 'P2', 'P3', 'P4', 'S1', 'S2', 'M1', 'M2']

const form = reactive({
  worker_type: 'parttime',
  job_grade: '',
  real_name: '',
  phone: '',
  province: '',
  city: '',
  id_card: '',
  gender: '',
  alipay_account: '',
  status: 'pending',
})
const profiles = ref<AssetWorkbenchProfile[]>([])
const saving = ref(false)
const hrSaving = ref(false)
const profileDetailLoading = ref(false)
const profileDetailError = ref('')
const settlementVisible = ref(true)
const visibilitySaving = ref(false)
const visibilityNotice = ref('')
const notice = ref('')
const selectedProfile = ref<AssetWorkbenchProfile | null>(null)
const route = useRoute()
const router = useRouter()
const { label: pageLabel, subtitle: pageSubtitle } = useRoutePageCopy('/settings/people')
const peopleRequest = usePageRequest(
  async () => {
    const bootstrap = await assetWorkbenchApi.bootstrap()
    if (!bootstrap.capabilities.includes('asset.workbench.profile.manage')) {
      return { bootstrap, profiles: [] as AssetWorkbenchProfile[] }
    }
    const focusedUserID = Number(route.query.user_id || 0)
    const roster = new Map<number, AssetWorkbenchProfile>()
    const pageSize = focusedUserID > 0 ? 1 : 100
    for (let page = 1; ; page++) {
      const result = await assetWorkbenchApi.listProfiles({
        page, page_size: pageSize,
        ...(focusedUserID > 0 ? { user_id: focusedUserID } : {}),
      })
      for (const row of result.items) roster.set(row.user_id, row)
      if (result.items.length < pageSize || page * pageSize >= result.total || focusedUserID > 0) break
    }
    return { bootstrap, profiles: [...roster.values()] }
  },
  null,
  '人员资料加载失败',
)
const loading = peopleRequest.loading
const error = peopleRequest.error
const capabilities = computed(() => new Set(peopleRequest.data.value?.bootstrap?.capabilities ?? []))
const canManageProfiles = computed(() => capabilities.value.has('asset.workbench.profile.manage'))
const canViewUploadOverview = computed(() => capabilities.value.has('asset.workbench.manage') || capabilities.value.has('asset.workbench.settlement'))
const hrForm = reactive({
  personnel_no: '',
  worker_type: 'parttime',
  job_grade: '',
  real_name: '',
  phone: '',
  province: '',
  city: '',
  id_card: '',
  gender: '',
  alipay_account: '',
  onboarded_at: '',
  grade_hidden: false,
  status: 'pending',
  reason: '',
})
const gradeOptions = computed(() => (hrForm.worker_type === 'fulltime' ? fulltimeGrades : parttimeGrades))
const availableSelfProvinces = computed(() => provinceOptions(form.province))
const availableSelfCities = computed(() => cityOptions(form.province, form.city))
const availableHRProvinces = computed(() => provinceOptions(hrForm.province))
const availableHRCities = computed(() => cityOptions(hrForm.province, hrForm.city))
const focusedUserID = computed(() => Number(route.query.user_id || 0))
const personnelQuery = ref('')
const personnelFilter = ref('all')
const searchingPersonnel = computed(() => canManageProfiles.value && Boolean(personnelQuery.value.trim()))
const personnelSuggestions = usePersonnelSuggestions('payee', personnelQuery, searchingPersonnel)
const matchingProfiles = computed(() => {
  const rows: (PersonnelSuggestion & { phone?: string })[] = searchingPersonnel.value ? personnelSuggestions.items.value : profiles.value.map(profile => ({
    user_id: profile.user_id,
    name: profile.real_name || `用户 ${profile.user_id}`,
    username: '',
    personnel_no: profile.personnel_no,
    phone: profile.phone,
    worker_type: profile.worker_type,
    job_grade: profile.job_grade,
    status: profile.status,
    access_disabled: profile.access_disabled,
  }))
  return rows.filter(matchesGradeFilter)
})
const pendingProfiles = computed(() => profiles.value.filter(profile => gradingState(profile) === 'pending'))
const readyProfiles = computed(() => profiles.value.filter(profile => gradingState(profile) === 'ready'))
const selectedProfileNeedsGrade = computed(() => selectedProfile.value && gradingState(selectedProfile.value) === 'pending')
const cannotSaveHRProfile = computed(() => !selectedProfile.value || hrSaving.value || profileDetailLoading.value || !!profileDetailError.value || (hrForm.status === 'active' && !hrForm.job_grade))
let profileDetailRequestID = 0
type GradeState = Pick<PersonnelSuggestion, 'status' | 'worker_type' | 'job_grade' | 'access_disabled'>

function gradingState(profile: GradeState) {
  if (profile.access_disabled) return 'disabled'
  return profile.status === 'active' && profile.worker_type && profile.job_grade ? 'ready' : 'pending'
}

function matchesGradeFilter(profile: GradeState) {
  return personnelFilter.value === 'all' || gradingState(profile) === personnelFilter.value
}

const gradingLabels = { pending: '待定级', ready: '可计价', disabled: '已停用' }
const gradingTones = { pending: 'warn', ready: 'success', disabled: 'danger' } as const

watch(personnelFilter, () => {
  if (selectedProfile.value && !matchesGradeFilter(selectedProfile.value)) clearSelectedProfile()
})

async function loadPeople() {
  const data = await peopleRequest.run()
  if (!data) return
  if (data.bootstrap.profile) {
    Object.assign(form, {
      worker_type: data.bootstrap.profile.worker_type || 'parttime',
      job_grade: data.bootstrap.profile.job_grade || '',
      real_name: data.bootstrap.profile.real_name || '',
      phone: data.bootstrap.profile.phone || '',
      province: data.bootstrap.profile.province || '',
      city: data.bootstrap.profile.city || '',
      id_card: data.bootstrap.profile.id_card || '',
      gender: data.bootstrap.profile.gender || '',
      alipay_account: data.bootstrap.profile.alipay_account || '',
      status: data.bootstrap.profile.status || 'pending',
    })
  }
  profiles.value = data.profiles
  const selectedUserID = selectedProfile.value?.user_id
  const eligible = profiles.value.filter(matchesGradeFilter)
  const target = eligible.find(profile => profile.user_id === selectedUserID)
    ?? eligible.find(profile => gradingState(profile) === 'pending')
    ?? eligible.find(profile => focusedUserID.value > 0 || gradingState(profile) === 'ready')
  if (target) await selectProfileRecord(target.user_id)
  else clearSelectedProfile()
  if (searchingPersonnel.value) void personnelSuggestions.search()
}

async function saveProfile() {
  const validationError = validateClientProfile(form)
  if (validationError) {
    notice.value = ''
    error.value = validationError
    return
  }
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    const saved = await assetWorkbenchApi.upsertMyProfile({
      worker_type: form.worker_type,
      real_name: form.real_name,
      phone: form.phone,
      province: form.province,
      city: form.city,
      id_card: form.id_card.trim().toUpperCase(),
      gender: form.gender as 'female' | 'male',
      alipay_account: form.alipay_account,
      reason: 'self profile update',
    })
    Object.assign(form, {
      real_name: saved.real_name || '',
      phone: saved.phone || '',
      province: saved.province || '',
      city: saved.city || '',
      id_card: saved.id_card || '',
      gender: saved.gender || '',
      alipay_account: saved.alipay_account || '',
      status: saved.status || 'pending',
    })
    notice.value = saved.pii_completed ? '资料已保存' : '资料已保存，仍有待补字段'
  } catch (err) {
    error.value = err instanceof Error ? err.message : '资料保存失败'
  } finally {
    saving.value = false
  }
}

function fillHRForm(profile: AssetWorkbenchProfile, includePII: boolean) {
  settlementVisible.value = profile.settlement_visible !== false
  visibilityNotice.value = ''
  Object.assign(hrForm, {
    personnel_no: profile.personnel_no ?? '',
    worker_type: profile.worker_type || 'parttime',
    job_grade: profile.job_grade || '',
    real_name: profile.real_name || '',
    phone: includePII ? profile.phone || '' : '',
    province: profile.province || '',
    city: profile.city || '',
    id_card: includePII ? profile.id_card || '' : '',
    gender: profile.gender || '',
    alipay_account: includePII ? profile.alipay_account || '' : '',
    onboarded_at: formatDateInput(profile.onboarded_at),
    grade_hidden: profile.grade_hidden === true,
    status: profile.status || 'pending',
    reason: '',
  })
}

async function selectProfileRecord(userID: number) {
  const requestID = ++profileDetailRequestID
  const profile = profiles.value.find(row => row.user_id === userID)
  selectedProfile.value = profile ?? null
  if (profile) fillHRForm(profile, false)
  profileDetailLoading.value = true
  profileDetailError.value = ''
  try {
    const detail = await assetWorkbenchApi.getProfile(userID)
    if (requestID !== profileDetailRequestID) return
    if (!matchesGradeFilter(detail)) {
      clearSelectedProfile()
      return
    }
    selectedProfile.value = detail
    fillHRForm(detail, true)
  } catch (err) {
    if (requestID !== profileDetailRequestID) return
    profileDetailError.value = err instanceof Error ? err.message : '完整资料加载失败'
  } finally {
    if (requestID === profileDetailRequestID) profileDetailLoading.value = false
  }
}

async function clearFocusedProfile() {
  await router.replace({ path: '/settings/people' })
  await loadPeople()
}

function clearSelectedProfile() {
  profileDetailRequestID += 1
  profileDetailLoading.value = false
  profileDetailError.value = ''
  selectedProfile.value = null
}

async function saveSettlementVisibility() {
  const profile = selectedProfile.value
  if (!profile || visibilitySaving.value) return
  const visible = settlementVisible.value
  visibilitySaving.value = true
  visibilityNotice.value = ''
  try {
    await assetWorkbenchApi.setSettlementVisibility(profile.user_id, visible)
    profiles.value = profiles.value.map((row) => row.user_id === profile.user_id ? { ...row, settlement_visible: visible } : row)
    if (selectedProfile.value?.user_id === profile.user_id) {
      selectedProfile.value = { ...selectedProfile.value, settlement_visible: visible }
      visibilityNotice.value = visible ? '已开放该人员的客户端结算页。' : '已关闭该人员的客户端结算页；工资和计件记录保持不变。'
    }
  } catch (err) {
    if (selectedProfile.value?.user_id === profile.user_id) visibilityNotice.value = err instanceof Error ? err.message : '展示权限保存失败，请重试。'
  } finally { visibilitySaving.value = false }
}

async function goToPendingSubmissions() {
  await router.push(canViewUploadOverview.value ? { path: '/upload-overview' } : { path: '/drive', query: { scope: 'orders' } })
}

async function saveHRProfile() {
  const profile = selectedProfile.value
  if (!profile) return
  if (hrForm.status === 'active' && !hrForm.job_grade) {
    error.value = '设为可计价前请选择岗级；仅补全资料时请保留待定级状态。'
    return
  }
	const identityError = validateProfileIdentity(hrForm)
	if (identityError) { error.value = identityError; return }
  hrSaving.value = true
  error.value = ''
  notice.value = ''
  try {
    await assetWorkbenchApi.upsertProfile(profile.user_id, {
      ...(hrForm.personnel_no !== (profile.personnel_no ?? '') ? { personnel_no: hrForm.personnel_no } : {}),
      worker_type: hrForm.worker_type,
      job_grade: hrForm.job_grade,
      real_name: hrForm.real_name,
      phone: hrForm.phone || undefined,
      province: hrForm.province,
      city: hrForm.city,
      id_card: hrForm.id_card.trim().toUpperCase() || undefined,
      gender: hrForm.gender,
      alipay_account: hrForm.alipay_account || undefined,
      onboarded_at: hrForm.onboarded_at ? `${hrForm.onboarded_at}T00:00:00+08:00` : undefined,
      grade_hidden: hrForm.grade_hidden,
      status: hrForm.status,
      reason: hrForm.reason || '管理人员资料',
    })
    notice.value = `已更新 ${hrForm.real_name || profile.user_id} 的人员资料`
    await loadPeople()
  } catch (err) {
    error.value = err instanceof Error ? err.message : '人员资料更新失败'
  } finally {
    hrSaving.value = false
  }
}

function formatDateInput(value?: string) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value.slice(0, 10)
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Shanghai' }).format(date)
}

onMounted(() => {
  void loadPeople()
})
</script>

<template>
  <section class="aw-page-stack">
    <div class="aw-page-bar">
      <div class="aw-page-bar__copy">
        <p class="aw-eyebrow">设置 · 人事</p>
        <h2>{{ pageLabel }}</h2>
        <p>{{ pageSubtitle }}。工作台资料只服务资产交付和计件结算。岗级变化只影响新的提交快照。</p>
      </div>
      <div class="aw-page-bar__actions">
        <button class="aw-secondary-button" type="button" :disabled="loading" @click="loadPeople">
          {{ loading ? '刷新中' : '刷新' }}
        </button>
        <button v-if="canManageProfiles" class="aw-primary-button" type="button" :disabled="cannotSaveHRProfile" @click="saveHRProfile">保存人员资料</button>
        <button v-else class="aw-primary-button" type="button" :disabled="saving" @click="saveProfile">保存我的资料</button>
      </div>
    </div>
    <p v-if="notice" class="aw-inline-alert" role="status">{{ notice }}</p>
    <p v-if="error" class="aw-inline-alert" role="alert">{{ error }}</p>

    <div v-if="profiles.length" class="aw-panel aw-grade-console">
      <div class="aw-panel__head">
        <div>
          <h3>人员定级处理台</h3>
          <p class="aw-copy">先选人员，再维护人员类型、岗级和状态。状态为“可计价”后，新的上传会直接进入计价。</p>
        </div>
        <div class="aw-inline-actions aw-inline-actions--compact">
          <span class="aw-chip aw-chip--warn">待定级 {{ pendingProfiles.length }}</span>
          <span class="aw-chip aw-chip--success">可计价 {{ readyProfiles.length }}</span>
        </div>
      </div>

      <div class="aw-grade-console__body">
        <div class="aw-grade-queue">
          <div class="aw-grade-queue__head">
            <span>人员名单</span>
            <button v-if="focusedUserID > 0" class="aw-secondary-button" type="button" @click="clearFocusedProfile">
              查看全部
            </button>
          </div>
          <div class="aw-inline-actions aw-inline-actions--compact">
            <span class="aw-chip aw-chip--warn">待定级 {{ pendingProfiles.length }}</span>
            <span class="aw-chip aw-chip--success">可计价 {{ readyProfiles.length }}</span>
          </div>
          <div class="aw-personnel-filters">
            <input v-model="personnelQuery" type="search" maxlength="80" aria-label="搜索人员名单" placeholder="姓名、拼音或人员编号" />
            <select v-model="personnelFilter" aria-label="定级状态">
              <option value="all">全部状态</option>
              <option value="pending">待定级</option>
              <option value="ready">可计价</option>
            </select>
          </div>
          <p v-if="personnelSuggestions.loading.value" class="aw-copy" role="status">正在查找人员…</p>
          <p v-else-if="personnelSuggestions.error.value" class="aw-inline-alert aw-inline-alert--warning" role="status">{{ personnelSuggestions.error.value }}</p>
          <div v-else-if="matchingProfiles.length" class="aw-grade-queue__list aw-grade-queue__list--scroll">
            <button
              v-for="person in matchingProfiles"
              :key="person.user_id"
              type="button"
              class="aw-grade-queue__item"
              :class="{ 'aw-grade-queue__item--active': selectedProfile?.user_id === person.user_id }"
              @click="selectProfileRecord(person.user_id)"
            >
              <span class="aw-grade-queue__item-head">
                <strong>{{ person.name }}</strong>
                <span :class="chipClass(gradingTones[gradingState(person)])">{{ gradingLabels[gradingState(person)] }}</span>
              </span>
              <span>{{ workerTypeMeta(person.worker_type).label }} · {{ person.job_grade || '未定级' }} · 编号 {{ person.personnel_no || person.user_id }}</span>
              <span v-if="person.username || person.phone">{{ person.username || maskPhone(person.phone) }}</span>
            </button>
          </div>
          <p v-else-if="searchingPersonnel || profiles.length" class="aw-copy" role="status">没有匹配的人员</p>
          <div v-else class="aw-grade-queue__empty">
            <strong>当前没有可维护人员</strong>
            <span>刷新后仍为空时，请先在成员管理中开通资产工作台账号。</span>
          </div>
          <button class="aw-secondary-button" type="button" @click="goToPendingSubmissions">查看待定级作品</button>
        </div>

        <div v-if="selectedProfile" class="aw-grade-editor">
          <div class="aw-grade-editor__head">
            <div>
              <p class="aw-eyebrow">当前人员</p>
              <h3>{{ selectedProfile.real_name || `用户 ${selectedProfile.user_id}` }}</h3>
              <p class="aw-copy">人员编号 {{ selectedProfile.personnel_no || selectedProfile.user_id }} · {{ maskPhone(selectedProfile.phone) }}</p>
            </div>
            <span :class="chipClass(gradingTones[gradingState(selectedProfile)])">
              {{ gradingLabels[gradingState(selectedProfile)] }}
            </span>
          </div>
          <div v-if="selectedProfileNeedsGrade" class="aw-inline-alert">
            该人员尚未定级，可以先保存联系和收款资料。选择岗级并设为“可计价”后，系统会自动重新计算历史待定级作品；没有有效单价的作品仍保持未计价。
          </div>
          <div v-if="profileDetailLoading" class="aw-inline-alert">正在读取完整人员资料，请稍候。</div>
          <div v-else-if="profileDetailError" class="aw-inline-alert">{{ profileDetailError }}</div>
          <div class="aw-panel">
            <div class="aw-panel__head">
              <div>
                <h4>客户端结算展示</h4>
                <p class="aw-copy">关闭后，普通客户端的收入页、网盘、台账、预览及导出均不展示收入金额；不影响上传、实际计件金额和管理端结算。请刷新或重新进入客户端同步展示权限。</p>
              </div>
              <span class="aw-chip" :class="selectedProfile.settlement_visible === false ? 'aw-chip--neutral' : 'aw-chip--success'">{{ selectedProfile.settlement_visible === false ? '已关闭' : '已开放' }}</span>
            </div>
            <div class="aw-inline-actions">
              <div class="aw-toggle-control">
                <button class="aw-switch-button" :class="{ 'is-on': settlementVisible }" type="button" role="switch" aria-label="允许此人查看客户端结算页" :aria-checked="settlementVisible" :disabled="visibilitySaving || profileDetailLoading || !!profileDetailError" @click="settlementVisible = !settlementVisible"><span aria-hidden="true" /></button>
                <span>允许此人查看客户端结算页</span>
              </div>
              <button class="aw-secondary-button" type="button" :disabled="visibilitySaving || profileDetailLoading || !!profileDetailError || settlementVisible === (selectedProfile.settlement_visible !== false)" @click="saveSettlementVisibility">{{ visibilitySaving ? '保存中' : '保存展示权限' }}</button>
            </div>
            <p v-if="visibilityNotice" role="status" class="aw-copy">{{ visibilityNotice }}</p>
          </div>
          <div class="aw-form-grid">
            <label>
              人员编号
              <input v-model.trim="hrForm.personnel_no" :disabled="profileDetailLoading || !!profileDetailError" maxlength="32" pattern="[A-Za-z0-9_\-]+" :placeholder="`默认 ${selectedProfile.user_id}`" />
            </label>
            <label>
              人员类型
              <select v-model="hrForm.worker_type">
                <option value="parttime">兼职</option>
                <option value="fulltime">全职</option>
              </select>
            </label>
            <label>
              岗级
              <select v-model="hrForm.job_grade">
                <option value="">未定级</option>
                <option v-for="grade in gradeOptions" :key="grade" :value="grade">{{ grade }}</option>
              </select>
            </label>
            <label>
              状态
              <select v-model="hrForm.status">
                <option value="active">可计价</option>
                <option value="pending">待定级</option>
                <option value="suspended">暂停</option>
              </select>
            </label>
            <label>
              姓名
              <input v-model="hrForm.real_name" />
            </label>
            <label>
              入职时间
              <input v-model="hrForm.onboarded_at" type="date" />
            </label>
            <label class="aw-inline-check">
              <input v-model="hrForm.grade_hidden" type="checkbox" />
              <span>客户端隐藏定级</span>
            </label>
            <label>
              手机
              <input v-model="hrForm.phone" autocomplete="tel" :disabled="profileDetailLoading" />
            </label>
            <label>
              身份证号
              <input v-model="hrForm.id_card" autocomplete="off" minlength="18" maxlength="18" pattern="[0-9]{17}[0-9Xx]" placeholder="18位，末位可为X" :disabled="profileDetailLoading" />
            </label>
            <label>
              性别
              <select v-model="hrForm.gender">
                <option value="">不填写</option>
                <option value="female">女</option>
                <option value="male">男</option>
              </select>
            </label>
            <label>
              支付宝账号
              <input v-model="hrForm.alipay_account" autocomplete="off" :disabled="profileDetailLoading" />
            </label>
            <label>
              省份
              <select v-model="hrForm.province" autocomplete="address-level1" @change="hrForm.city = ''">
                <option value="">请选择省份</option>
                <option v-for="province in availableHRProvinces" :key="province" :value="province">{{ province }}</option>
              </select>
            </label>
            <label>
              城市
              <select v-model="hrForm.city" autocomplete="address-level2" :disabled="!hrForm.province">
                <option value="">请选择城市</option>
                <option v-for="city in availableHRCities" :key="city" :value="city">{{ city }}</option>
              </select>
            </label>
            <label class="aw-form-grid__full">
              变更原因
              <input v-model="hrForm.reason" placeholder="定级、转岗、资料补录" />
            </label>
          </div>
          <div class="aw-inline-actions">
            <button class="aw-primary-button" type="button" :disabled="cannotSaveHRProfile" @click="saveHRProfile">
              {{ profileDetailLoading ? '正在读取资料' : hrSaving ? '保存中' : '保存人员资料' }}
            </button>
            <button class="aw-secondary-button" type="button" @click="clearSelectedProfile">取消选择</button>
          </div>
        </div>
        <div v-else class="aw-grade-editor aw-grade-editor--empty">
          <p v-if="profileDetailLoading" role="status">正在读取人员资料…</p>
          <p v-else-if="profileDetailError" class="aw-inline-alert aw-inline-alert--error" role="alert">{{ profileDetailError }}</p>
          <template v-else>
            <strong>请选择人员</strong>
            <span>从左侧人员名单选择姓名后，再维护人员类型、岗级、证件和支付资料。</span>
          </template>
        </div>
      </div>
    </div>

    <div v-if="!canManageProfiles" class="aw-two-column">
      <div class="aw-panel">
        <div class="aw-panel__head">
          <div>
            <h3>我的资料</h3>
            <p class="aw-copy">这里的信息会用于之后的上传计价。</p>
          </div>
          <span :class="chipClass(profileStatusMeta(form.status).tone)">{{ profileStatusMeta(form.status).label }}</span>
        </div>
        <div class="aw-form-grid">
          <label>
            人员类型
            <select v-model="form.worker_type" disabled>
              <option value="parttime">兼职</option>
              <option value="fulltime">全职</option>
            </select>
          </label>
          <label>
            岗级
            <input v-model="form.job_grade" disabled placeholder="HR 定级后显示" />
          </label>
          <label>
            <span>姓名 <small class="aw-field__mark">必填</small></span>
            <input v-model="form.real_name" required />
          </label>
          <label>
            <span>手机号 <small class="aw-field__mark">必填</small></span>
            <input v-model="form.phone" autocomplete="tel" required />
          </label>
          <label>
            <span>省份 <small class="aw-field__mark">必填</small></span>
            <select v-model="form.province" autocomplete="address-level1" required @change="form.city = ''">
              <option value="">请选择省份</option>
              <option v-for="province in availableSelfProvinces" :key="province" :value="province">{{ province }}</option>
            </select>
          </label>
          <label>
            <span>城市 <small class="aw-field__mark">必填</small></span>
            <select v-model="form.city" autocomplete="address-level2" required :disabled="!form.province">
              <option value="">请选择城市</option>
              <option v-for="city in availableSelfCities" :key="city" :value="city">{{ city }}</option>
            </select>
          </label>
          <label>
            <span>身份证号 <small class="aw-field__mark">必填</small></span>
            <input v-model="form.id_card" autocomplete="off" minlength="18" maxlength="18" pattern="[0-9]{17}[0-9Xx]" placeholder="18位，末位可为X" required />
          </label>
          <label>
            <span>性别 <small class="aw-field__mark">必填</small></span>
            <select v-model="form.gender" required>
              <option value="" disabled>请选择性别</option>
              <option value="female">女</option>
              <option value="male">男</option>
            </select>
          </label>
          <label>
            <span>支付宝账号 <small class="aw-field__mark">必填</small></span>
            <input v-model="form.alipay_account" autocomplete="off" required />
          </label>
        </div>
      </div>

      <div class="aw-panel">
        <div class="aw-panel__head">
          <h3>资料用途</h3>
          <span class="aw-chip aw-chip--neutral">隐私保护</span>
        </div>
        <p class="aw-copy">
          工作台资料只服务资产交付和计件结算，不用于其他业务页面。
        </p>
        <p class="aw-copy">
          身份证、手机号、支付账号默认脱敏展示；查看和导出完整信息会留下操作记录。
        </p>
      </div>
    </div>

  </section>
</template>
