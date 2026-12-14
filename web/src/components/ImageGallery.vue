<template>
  <div class="image-gallery">
    <p v-if="!images.length" class="no-images">No images uploaded yet</p>
    <ul v-else class="image-list">
      <li v-for="image in images" :key="image.id" class="image-row">
        <a
          :href="image.url"
          target="_blank"
          rel="noopener"
          class="image-link"
          title="View full image"
        >
          <img :src="image.url" :alt="image.alt_text || image.type" loading="lazy" />
        </a>
        <span class="image-type">{{ image.type }}</span>
        <button
          type="button"
          class="delete-btn"
          title="Delete image"
          :disabled="deletingId !== null"
          :aria-busy="deletingId === image.id"
          @click="handleDelete(image.id)"
        >
          <TrashIcon class="delete-icon" aria-hidden="true" />
        </button>
      </li>
    </ul>
    <p v-if="errorMessage" class="delete-error" role="alert">{{ errorMessage }}</p>
  </div>
</template>

<script setup lang="ts">
import { TrashIcon } from '@heroicons/vue/24/outline'
import { ref } from 'vue'

import { removeImage } from '@/services/api'
import type { Image } from '@/types'

defineProps<{
  images: Image[]
}>()

const emit = defineEmits<{
  'image-deleted': [imageId: string]
}>()

const deletingId = ref<string | null>(null)
const errorMessage = ref('')

const handleDelete = async (imageId: string) => {
  deletingId.value = imageId
  errorMessage.value = ''
  try {
    await removeImage(imageId)
    emit('image-deleted', imageId)
  } catch {
    errorMessage.value = 'Could not delete the image. Please try again.'
  } finally {
    deletingId.value = null
  }
}
</script>

<style scoped>
.image-gallery {
  margin: 20px 0;
  min-width: 0;
}

.no-images {
  padding: 24px;
  text-align: center;
  color: var(--muted-text-color);
  background: var(--subtle-background);
  border: 1px solid var(--border-color);
  border-radius: var(--control-radius);
}

.image-list {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  list-style: none;
  margin: 0;
  padding: 0;
}

.image-row {
  flex: 1 1 200px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  border: 1px solid var(--border-color);
  border-radius: var(--control-radius);
  background: var(--surface-background);
}

.image-link {
  flex: none;
  border-radius: var(--control-radius);
}

.image-link img {
  display: block;
  width: 64px;
  height: 64px;
  object-fit: contain;
  border-radius: var(--control-radius);
  background: var(--image-background);
}

.image-type {
  flex: 1;
  min-width: 0;
  font-size: 14px;
  text-transform: capitalize;
}

.delete-btn {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  color: var(--disabled-text-color);
  min-width: 44px;
  min-height: 44px;
  padding: 10px;
}

.delete-btn:hover:not(:disabled) {
  background: var(--accent-background);
  color: var(--accent-color);
}

.delete-icon {
  width: 18px;
  height: 18px;
}

.delete-error {
  margin-top: 12px;
  color: var(--error-color);
}
</style>
