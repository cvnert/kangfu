<script setup lang="ts">
import { ref, watch } from "vue";
import AppSelect from "./AppSelect.vue";
interface Fact {
  topic: string;
  fact: string;
  when: string;
  owner: string;
}
const props = defineProps<{ content: Record<string, string> }>();
const facts = ref<Fact[]>([]);
watch(
  () => props.content,
  (c) => {
    facts.value = JSON.parse(c.disclosures || "[]");
  },
  { immediate: true },
);
watch(
  facts,
  (v) => {
    props.content.disclosures = JSON.stringify(v);
  },
  { deep: true },
);
</script>
<template>
  <section class="panel form-stack">
    <div class="panel-title">
      <h2>陪同家属与信息披露</h2>
      <button
        type="button"
        :disabled="facts.length >= 15"
        @click="
          facts.push({ owner: 'patient', when: 'asked', topic: '', fact: '' })
        "
      >
        ＋ 添加信息
      </button>
    </div>
    <div class="form-grid">
      <label
        >陪同家属身份<input
          maxlength="30"
          v-model.trim="content.familyRole"
          placeholder="例如，妻子。留空时仅问患者"
      /></label>
      <label v-if="content.familyRole"
        >家属掌握的情况<textarea
          v-model="content.familyFacts"
          rows="2"
          maxlength="1000"
          placeholder="记录家属观察，可以和患者说法不同"
        />
      </label>
    </div>
    <p class="muted">
      仅填写教学虚构资料。隐藏内容请在这里单独录入，避免重复写入公开资料。重要安全信息请放在常规资料中。信任条件从第
      4 档起生效。
    </p>
    <div v-for="(item, i) in facts" :key="i" class="form-grid evidence">
      <label
        >知情人<AppSelect
          label="知情人"
          v-model="item.owner"
          :options="[
            { label: '患者', value: 'patient' },
            { label: '家属', value: 'family', disabled: !content.familyRole },
          ]"
      /></label>
      <label
        >披露条件<AppSelect
          label="披露条件"
          v-model="item.when"
          :options="[
            { label: '询问相关主题', value: 'asked' },
            { label: '具体追问', value: 'specific' },
            { label: '信任较高且问及', value: 'trust' },
          ]"
      /></label>
      <label
        >询问主题<input
          v-model.trim="item.topic"
          required
          maxlength="60"
          placeholder="如家庭照护压力"
      /></label>
      <label
        >可披露的事实<textarea
          rows="2"
          v-model.trim="item.fact"
          required
          maxlength="400"
        />
      </label>
      <button type="button" class="text-button" @click="facts.splice(i, 1)">
        移除第 {{ i + 1 }} 条
      </button>
    </div>
  </section>
</template>
