<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useTeacher } from "../../core/data";
import type { Taxon } from "../../core/types";
import { localId } from "../../core/format";
import { api, errorText } from "../../core/api";
import PageHead from "../../components/PageHead.vue";
import Modal from "../../components/Modal.vue";
const store = useTeacher(),
  active = ref(""),
  error = ref(""),
  busy = ref(false);
const edit = ref<(Taxon & { kind: "types" | "diseases" }) | null>(null);
const types = computed(() =>
  [...store.data.rehab_types].sort(
    (a, b) => (a.sort_order || 0) - (b.sort_order || 0),
  ),
);
const diseases = computed(() =>
  store.data.diseases
    .filter((d) => !active.value || d.rehab_type_id === active.value)
    .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0)),
);
function open(kind: "types" | "diseases", item?: Taxon) {
  error.value = "";
  edit.value = {
    id: "",
    name: "",
    enabled: true,
    rehab_type_id: active.value,
    sort_order: 0,
    ...item,
    kind,
  };
}
async function save() {
  if (!edit.value) return;
  busy.value = true;
  error.value = "";
  try {
    const { kind, ...item } = edit.value;
    const list =
      kind === "types" ? store.data.rehab_types : store.data.diseases;
    item.name = item.name.trim();
    if (!item.name || (kind === "diseases" && !item.rehab_type_id))
      throw new Error("请填写名称及所属类型");
    if (
      list.some(
        (x) =>
          x.id !== item.id &&
          x.name === item.name &&
          (kind === "types" || x.rehab_type_id === item.rehab_type_id),
      )
    )
      throw new Error("同一分类下名称不能重复");
    item.id ||= localId(kind);
    await store.sync(
      kind === "types" ? { rehab_types: [item] } : { diseases: [item] },
    );
    edit.value = null;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function remove(kind: string, item: Taxon) {
  if (!confirm(`删除“${item.name}”？仍被引用的分类会保留。`)) return;
  busy.value = true;
  error.value = "";
  try {
    await api(`/v1/teacher/catalog/${kind}/${item.id}`, "DELETE");
    await store.load(true);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function toggle(item: Taxon) {
  busy.value = true;
  error.value = "";
  try {
    await store.sync({ rehab_types: [{ ...item, enabled: !item.enabled }] });
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <PageHead
    title="分类管理"
    description="维护康复类型和病种；修改名称保留原有病例关联。"
    ><RouterLink class="button-link" to="/teacher/cases">返回题库</RouterLink
    ><button class="primary" @click="open('types')">＋ 新建康复类型</button
    ><button @click="open('diseases')">＋ 新建病种</button></PageHead
  >
  <p v-if="error && !edit" class="error">{{ error }}</p>
  <div class="two-column">
    <section class="panel">
      <h2>康复类型</h2>
      <div v-for="t in types" :key="t.id" class="evidence">
        <div class="panel-title">
          <button class="text-button" @click="active = t.id">
            {{ t.name }}</button><span
            class="badge"
            :class="t.enabled ? 'good' : 'warn'"
            >{{ t.enabled ? "启用" : "停用" }}</span
          >
        </div>
        <p class="muted">
          排序 {{ t.sort_order || 0 }} ·
          {{ store.data.cases.filter((c) => c.rehab_type_id === t.id).length }}
          道病例
        </p>
        <div class="actions">
          <button @click="open('types', t)">编辑</button
          ><button :disabled="busy" @click="toggle(t)">
            {{ t.enabled ? "停用" : "启用" }}</button
          ><button :disabled="busy" @click="remove('types', t)">删除</button
          ><RouterLink :to="{ path: '/teacher/cases', query: { type: t.id } }"
            >查看病例</RouterLink
          >
        </div>
      </div>
    </section>
    <section class="panel">
      <div class="panel-title">
        <h2>病种</h2>
        <AppSelect
          v-model="active"
          label="筛选康复类型"
          :options="[
            { label: '全部类型', value: '' },
            ...types.map((t) => ({ label: String(t.name), value: t.id })),
          ]"
        />
      </div>
      <div v-for="d in diseases" :key="d.id" class="evidence">
        <strong>{{ d.name }}</strong>
        <p class="muted">
          {{ types.find((t) => t.id === d.rehab_type_id)?.name }} ·
          {{ store.data.cases.filter((c) => c.disease_id === d.id).length }}
          道病例 · 排序 {{ d.sort_order || 0 }}
        </p>
        <div class="actions">
          <button @click="open('diseases', d)">编辑</button
          ><button :disabled="busy" @click="remove('diseases', d)">删除</button>
        </div>
      </div>
      <p v-if="!diseases.length" class="notice">暂无病种</p>
    </section>
  </div>
  <Modal
    v-if="edit"
    :title="
      (edit.id ? '编辑' : '新增') +
      (edit.kind === 'types' ? '康复类型' : '病种')
    "
    @close="!busy && (edit = null)"
    ><form class="form-stack" @submit.prevent="save">
      <label>名称<input v-model="edit.name" required maxlength="60" /></label
      ><label v-if="edit.kind === 'diseases'"
        >所属类型<AppSelect
          v-model="edit.rehab_type_id"
          required
          :label="'所属类型'"
          :options="[
            { label: '请选择', value: '' },
            ...types.map((t) => ({ label: String(t.name), value: t.id })),
          ]" /></label
      ><label
        >排序（较小的排前面）<input
          type="number"
          v-model.number="edit.sort_order" /></label
      ><label v-if="edit.kind === 'types'" class="check"
        ><input v-model="edit.enabled" type="checkbox" />启用类型</label
      >
      <p v-if="error" class="error">{{ error }}</p>
      <button class="primary" :disabled="busy">保存</button>
    </form></Modal
  >
</template>
