<template>
  <div class="image-uploader">
    <div class="uploader-container">
      <div class="upload-section">
        <div class="form-row">
          <select v-model="imageType" class="image-type-select">
            <option
              v-for="option in availableImageTypes"
              :key="option.value"
              :value="option.value"
              :disabled="option.disabled"
            >
              {{ option.label }}
            </option>
          </select>
          <input
            ref="fileInput"
            type="file"
            accept="image/jpeg,image/png"
            class="file-input"
            :tabindex="0"
            @change="handleFileSelect"
          />
          <button
            type="button"
            class="upload-btn"
            :disabled="!selectedFile || uploading"
            :tabindex="0"
            @click="handleUpload"
            @keydown.enter="handleUpload"
          >
            <template v-if="uploading">
              <LoadingSpinner class="upload-spinner" />
              <span>Uploading…</span>
            </template>
            <span v-else>Upload Image</span>
          </button>
        </div>

        <div v-if="selectedFile" class="file-preview">
          <span class="file-info">
            {{ selectedFile.name }} ({{ (selectedFile.size / 1024 / 1024).toFixed(2) }} MB)
          </span>
        </div>

        <div v-if="transformOptions.openai">
          <button
            type="button"
            class="assistant-button"
            :disabled="uploading"
            :aria-expanded="transform"
            aria-controls="image-assistant"
            @click="transform = !transform"
          >
            <SparklesIcon class="assistant-icon" aria-hidden="true" />
            <span>Enhance image</span>
          </button>
          <div v-if="transform" id="image-assistant" class="assistant-context">
            <textarea
              v-model="prompt"
              class="assistant-input"
              aria-label="Enhancement instructions"
              placeholder="Optional context or instructions…"
              :disabled="uploading"
              rows="2"
              maxlength="4000"
            ></textarea>
          </div>
        </div>
        <div v-else-if="transformOptions.rembg" class="checkbox-row">
          <label class="checkbox-label">
            <input v-model="transform" type="checkbox" :tabindex="0" />
            Remove background
          </label>
        </div>

        <div v-if="errorMessage" class="error-message">{{ errorMessage }}</div>
        <div v-if="successMessage" class="success-message">{{ successMessage }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { SparklesIcon } from '@heroicons/vue/24/outline'
import { ref, computed, watch } from 'vue'

import LoadingSpinner from './LoadingSpinner.vue'

import { uploadImage } from '@/services/api'
import type { Image, ImageType } from '@/types'
import { getAppConfig } from '@/utilities/config'

const props = defineProps<{
  productId: string
  images: Image[]
}>()

// Provide default for images
const images = computed(() => props.images || [])

const emit = defineEmits<{
  'upload-success': [images: Image[]]
  'upload-error': [error: unknown]
}>()

const fileInput = ref<HTMLInputElement | null>(null)
const selectedFile = ref<File | null>(null)
const imageType = ref<ImageType>('gallery')
const transform = ref(false)
const prompt = ref('')
const transformOptions = getAppConfig().image_transform_options
const uploading = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

// Compute available image types based on existing images
const availableImageTypes = computed(() => {
  const existingTypes = images.value.map((img) => img.type)
  const hasHero = existingTypes.includes('hero')
  const hasThumbnail = existingTypes.includes('thumbnail')

  const options = [
    { value: 'hero', label: 'Hero', disabled: hasHero },
    { value: 'thumbnail', label: 'Thumbnail', disabled: hasThumbnail },
    { value: 'gallery', label: 'Gallery', disabled: false },
  ]

  // Logic for defaults and enabled options
  if (!hasHero) {
    // No hero image - only allow hero
    return options.map((opt) => ({ ...opt, disabled: opt.value !== 'hero' }))
  }
  if (!hasThumbnail) {
    // Has hero but no thumbnail - only allow thumbnail
    return options.map((opt) => ({ ...opt, disabled: opt.value !== 'thumbnail' }))
  }
  // Has both hero and thumbnail - only allow gallery
  return options.map((opt) => ({ ...opt, disabled: opt.value !== 'gallery' }))
})

// Set default imageType based on available options
const setDefaultImageType = () => {
  const availableOption = availableImageTypes.value.find((opt) => !opt.disabled)
  if (availableOption) {
    imageType.value = availableOption.value as ImageType
  }
}

// Watch for changes in images to update default
watch(
  images,
  () => {
    setDefaultImageType()
  },
  { immediate: true }
)

const handleFileSelect = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    selectedFile.value = target.files[0]
    errorMessage.value = ''
    successMessage.value = ''
  }
}

const handleUpload = async () => {
  if (!selectedFile.value || !props.productId) return

  try {
    uploading.value = true
    errorMessage.value = ''
    successMessage.value = ''

    const images = await uploadImage(
      props.productId,
      selectedFile.value,
      imageType.value,
      transform.value,
      prompt.value
    )

    successMessage.value = 'Image uploaded successfully!'
    emit('upload-success', images)

    // Reset form
    resetForm()

    // Clear success message after 3 seconds
    setTimeout(() => {
      successMessage.value = ''
    }, 3000)
  } catch (error) {
    errorMessage.value = getErrorMessage(error)
    emit('upload-error', error)
  } finally {
    uploading.value = false
  }
}

const resetForm = () => {
  selectedFile.value = null
  setDefaultImageType()
  transform.value = false
  prompt.value = ''
  errorMessage.value = ''
  successMessage.value = ''
  if (fileInput.value) {
    fileInput.value.value = ''
  }
}

const getErrorMessage = (error: unknown) => {
  const status = (error as { response?: { status?: number } }).response?.status
  switch (status) {
    case 400:
      return 'Invalid request. Check the file format'
    case 401:
      return 'Unauthorized. Try logging in again'
    case 403:
      return 'Forbidden. You do not have permission to upload images'
    case 404:
      return 'Product not found'
    case 413:
      return 'File too large. Choose a smaller image'
    case 415:
      return 'Unsupported file format. Use JPG or PNG'
    case 422:
      return 'Unprocessable file. Resolution too high'
    default:
      return 'Something went wrong'
  }
}

// Expose methods for parent component
defineExpose({
  resetForm,
})
</script>

<style scoped>
.assistant-button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  padding: 4px 0;
  border: none;
  background: transparent;
  color: var(--muted-text-color);
  font-size: 12px;
  line-height: 16px;
}

.assistant-button:hover {
  background: transparent;
  color: var(--text-color);
}

.assistant-button:disabled {
  background: transparent;
  color: var(--disabled-text-color);
}

.assistant-icon {
  width: 14px;
  height: 14px;
  display: block;
  flex-shrink: 0;
}

.assistant-context {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 6px;
}

.assistant-input {
  width: 100%;
  box-sizing: border-box;
  padding: 8px;
  border: 1px solid var(--border-color);
  border-radius: var(--control-radius);
  font-family: inherit;
  font-size: 12px;
  line-height: 1.5;
  resize: vertical;
}

.assistant-input::placeholder {
  color: var(--subtle-text-color);
}

.image-uploader {
  margin: 20px 0;
}

.uploader-container {
  border: 1px solid var(--border-color);
  border-radius: var(--control-radius);
  padding: 15px;
  background-color: var(--subtle-background);
}

.upload-section {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.form-row {
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
  min-width: 0;
}

.image-type-select {
  padding: 8px;
  border: 1px solid var(--border-color);
  border-radius: var(--control-radius);
  font-size: 14px;
  background-color: var(--surface-background);
  min-width: 120px;
}

.image-type-select option:disabled {
  color: var(--subtle-text-color);
  background-color: var(--subtle-background);
}

.file-input {
  flex: 1;
  padding: 8px;
  border: 1px solid var(--border-color);
  border-radius: var(--control-radius);
  font-size: 14px;
  background-color: var(--surface-background);
  min-width: 200px;
}

.upload-btn {
  padding: 8px 16px;
  transition: background-color 0.2s;
  white-space: nowrap;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.upload-spinner {
  --spinner-color: var(--text-color);
}

.upload-btn:disabled {
  cursor: not-allowed;
}

.file-preview {
  padding: 8px;
  background-color: var(--subtle-background);
  border-radius: var(--control-radius);
  font-size: 14px;
}

.file-info {
  color: var(--muted-text-color);
}

.checkbox-row {
  display: flex;
  align-items: center;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  cursor: pointer;
}

.checkbox-label input[type='checkbox'] {
  margin: 0;
}

.error-message {
  color: var(--error-color);
  font-size: 14px;
  padding: 8px;
  background-color: var(--error-background);
  border: 1px solid var(--error-border-color);
  border-radius: var(--control-radius);
}

.success-message {
  color: var(--success-color);
  font-size: 14px;
  padding: 8px;
  background-color: var(--success-background);
  border: 1px solid var(--success-border-color);
  border-radius: var(--control-radius);
}

@media (max-width: 768px) {
  .form-row {
    flex-direction: column;
    align-items: stretch;
  }

  .file-input,
  .image-type-select,
  .upload-btn {
    width: 100%;
    min-width: 0;
  }
}
</style>
