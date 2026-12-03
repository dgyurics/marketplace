<template>
  <div class="key-value-editor">
    <div class="editor-container">
      <div v-for="(pair, index) in pairs" :key="pair.id" class="pair-row">
        <input
          v-model="pair.key"
          type="text"
          :placeholder="keyPlaceholder"
          class="pair-input"
          :class="{ 'pair-input--error': errors[index] }"
          :tabindex="0"
          @input="validateKey(index)"
        />
        <input
          v-model="pair.value"
          type="text"
          :placeholder="valuePlaceholder"
          class="pair-input"
          :tabindex="0"
          @input="emitValue"
        />
        <button
          type="button"
          class="remove-btn"
          :disabled="pairs.length === 1"
          :title="pairs.length === 1 ? 'Cannot remove the last pair' : 'Remove this pair'"
          :tabindex="0"
          @click="removePair(index)"
        >
          ×
        </button>
        <div v-if="errors[index]" class="error-message">{{ errors[index] }}</div>
      </div>
      <button type="button" class="add-btn" :tabindex="0" @click="addPair">
        + Add {{ pairName || 'Pair' }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  keyPlaceholder: {
    type: String,
    default: 'Key',
  },
  valuePlaceholder: {
    type: String,
    default: 'Value',
  },
  pairName: {
    type: String,
    default: 'Pair',
  },
  modelValue: {
    type: Object,
    default: () => ({}),
  },
  allowDuplicateKeys: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue'])

let nextPairId = 0
const pairs = ref([{ id: nextPairId++, key: '', value: '' }])
const errors = ref([])

// Helper function to safely trim only strings
const trimIfString = (value) => (typeof value === 'string' ? value.trim() : value)

// Initialize pairs from modelValue
const initializePairs = () => {
  const entries = Object.entries(props.modelValue)
  if (entries.length === 0) {
    pairs.value = [{ id: nextPairId++, key: '', value: '' }]
  } else {
    pairs.value = entries.map(([key, value]) => ({ id: nextPairId++, key, value }))
  }
  errors.value = new Array(pairs.value.length).fill('')
}

// Initialize on mount
initializePairs()

const addPair = () => {
  pairs.value.push({ id: nextPairId++, key: '', value: '' })
  errors.value.push('')
}

const removePair = (index) => {
  if (pairs.value.length > 1) {
    pairs.value.splice(index, 1)
    errors.value.splice(index, 1)
    emitValue()
  }
}

const validateKey = (index) => {
  const currentKey = trimIfString(pairs.value[index].key)

  if (!currentKey) {
    errors.value[index] = ''
    emitValue()
    return
  }

  if (!props.allowDuplicateKeys) {
    const duplicateIndex = pairs.value.findIndex(
      (pair, i) => i !== index && trimIfString(pair.key).toLowerCase() === currentKey.toLowerCase()
    )

    if (duplicateIndex !== -1) {
      errors.value[index] = 'Duplicate key'
      return
    }
  }

  errors.value[index] = ''
  emitValue()
}

const emitValue = () => {
  const result = {}
  pairs.value.forEach((pair) => {
    const key = trimIfString(pair.key)
    const value = trimIfString(pair.value)
    if (key && value) {
      result[key] = value
    }
  })
  emit('update:modelValue', result)
}

// Watch pairs for value changes
watch(
  pairs,
  () => {
    emitValue()
  },
  { deep: true }
)

// Expose validation state
const hasErrors = () => {
  return errors.value.some((error) => Boolean(error))
}

defineExpose({
  hasErrors,
  reset: () => {
    pairs.value = [{ id: nextPairId++, key: '', value: '' }]
    errors.value = ['']
    emitValue()
  },
})
</script>

<style scoped>
.key-value-editor {
  margin: 20px 0;
}

.key-value-editor h3 {
  font-size: 18px;
  margin-bottom: 15px;
  text-align: center;
}

.editor-container {
  border: 1px solid var(--border-color);
  border-radius: var(--control-radius);
  padding: 15px;
  background-color: var(--subtle-background);
}

.pair-row {
  position: relative;
  display: flex;
  gap: 5px;
  align-items: flex-start;
  margin-bottom: 10px;
}

.pair-input {
  flex: 1;
  min-width: 0;
  padding: 8px;
  border: 1px solid var(--input-border-color);
  border-radius: var(--control-radius);
  font-size: 14px;
  background-color: var(--surface-background);
  transition: border-color 0.2s;
}

.pair-input:focus {
  outline: none;
  border-color: var(--accent-color);
}

.pair-input.pair-input--error {
  border-color: var(--error-color);
}

.remove-btn {
  position: absolute;
  right: 5px;
  top: 50%;
  transform: translateY(-50%);
  width: 20px;
  height: 20px;
  border: none;
  background: rgba(255, 255, 255, 0.9);
  color: var(--muted-text-color);
  cursor: pointer;
  font-size: 14px;
  font-weight: bold;
  display: flex;
  align-items: center;
  justify-content: center;
  line-height: 1;
  border-radius: 3px;
  z-index: 1;
}

.remove-btn:disabled {
  color: var(--disabled-text-color);
  cursor: not-allowed;
}

.remove-btn:not(:disabled):hover {
  color: var(--text-color);
}

.add-btn {
  width: 100%;
  padding: 10px;
  border: 1px dashed var(--muted-text-color);
  background-color: transparent;
  color: var(--muted-text-color);
  border-radius: var(--control-radius);
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.add-btn:hover {
  background-color: var(--subtle-background);
  border-color: var(--text-color);
  color: var(--text-color);
}

.error-message {
  position: absolute;
  top: 100%;
  left: 0;
  color: var(--error-color);
  font-size: 12px;
  margin-top: 2px;
}

@media (max-width: 480px) {
  .pair-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
  }

  .pair-input {
    width: 100%;
    grid-column: 1;
  }

  .pair-input:first-child {
    grid-row: 1;
  }

  .pair-input:nth-child(2) {
    grid-row: 2;
    padding-right: 40px;
  }

  .remove-btn {
    position: static;
    grid-column: 1;
    grid-row: 2;
    justify-self: end;
    align-self: center;
    width: 36px;
    height: 36px;
    transform: none;
  }

  .error-message {
    position: static;
    grid-column: 1;
    grid-row: 3;
  }
}
</style>
