<template>
  <div class="product-detail-container">
    <div v-if="product" class="edit-form">
      <form @submit.prevent="handleSubmit">
        <div class="form-row">
          <InputText v-model="editProduct.name" label="name" required />
          <InputCurrency
            id="product-price"
            v-model="editProduct.price"
            label="Price"
            label-position="inside"
            required
          />
          <InputCurrency
            id="product-member-price"
            v-model="editProduct.member_price"
            label="Member price"
            label-position="inside"
          />
          <InputNumber v-model="editProduct.inventory" label="inventory" required />
          <InputNumber v-model="editProduct.cart_limit" label="cart limit" />
          <InputNumber v-model="editProduct.sort_order" label="sort order" min="0" />
          <InputText v-model="editProduct.tax_code" label="tax code" />
          <InputSelect v-model="editProduct.category" label="category" :options="categoryOptions" />
          <InputText v-model="editProduct.summary" label="summary" />
        </div>

        <div class="textarea-row">
          <InputTextArea v-model="editProduct.description" label="description"></InputTextArea>
        </div>

        <div class="checkbox-group">
          <label class="checkbox-label">
            <input v-model="editProduct.member_only" type="checkbox" />
            <span>Member Only</span>
          </label>
          <label class="checkbox-label">
            <input v-model="editProduct.featured" type="checkbox" />
            <span>Featured</span>
          </label>
          <label class="checkbox-label">
            <input v-model="editProduct.negotiable" type="checkbox" />
            <span>Negotiable</span>
          </label>
          <label class="checkbox-label">
            <input v-model="editProduct.borrow_only" type="checkbox" />
            <span>Borrow</span>
          </label>
        </div>

        <!-- Details Section -->
        <KeyValueEditor
          ref="detailsEditor"
          v-model="editProduct.details"
          title="Product Details"
          key-placeholder="Key (e.g., color, size, material)"
          value-placeholder="Value"
          pair-name="Detail"
          class="details-editor"
        />

        <!-- Image Gallery Section -->
        <ImageGallery :images="product.images || []" @image-deleted="handleImageDeleted" />

        <!-- Image Upload Section -->
        <ImageUploader
          :product-id="product.id"
          :images="product.images || []"
          @upload-success="handleImageUploadSuccess"
          @upload-error="handleImageUploadError"
        />

        <div class="form-actions">
          <button v-auth="'admin'" type="submit" class="btn-full-width mt-15" :tabindex="0">
            Save
          </button>
          <button type="button" class="btn-full-width btn-outline" :tabindex="0" @click="goBack">
            Cancel
          </button>
          <button
            v-auth="'admin'"
            type="button"
            class="btn-full-width btn-subtle"
            :tabindex="0"
            @click="handleDelete"
          >
            Remove
          </button>
        </div>
      </form>
    </div>

    <div v-if="errorMessage" class="error">{{ errorMessage }}</div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import {
  InputCurrency,
  InputNumber,
  InputText,
  KeyValueEditor,
  InputSelect,
  InputTextArea,
} from '@/components/forms'
import ImageGallery from '@/components/ImageGallery.vue'
import ImageUploader from '@/components/ImageUploader.vue'
import { getProductById, getCategories, updateProduct, removeProduct } from '@/services/api'

const route = useRoute()
const router = useRouter()

const product = ref(null)
const categories = ref([])
const detailsEditor = ref(null)
const errorMessage = ref('')

const categoryOptions = computed(() =>
  categories.value.map((category) => ({ value: category.slug, label: category.name }))
)

const editProduct = ref({
  name: '',
  price: null,
  member_price: null,
  borrow_only: false,
  summary: '',
  description: '',
  tax_code: '',
  details: {},
  category: '',
  inventory: '',
  cart_limit: '',
  featured: false,
  member_only: false,
  negotiable: false,
  sort_order: 0,
})

const fetchProduct = async () => {
  try {
    const productId = route.params.id
    const data = await getProductById(productId)
    product.value = data

    // Populate form with existing data
    editProduct.value = {
      name: data.name,
      price: data.price,
      member_price: data.member_price ?? null,
      borrow_only: data.borrow_only ?? false,
      summary: data.summary ?? '',
      description: data.description ?? '',
      tax_code: data.tax_code ?? '',
      details: data.details,
      category: data.category?.slug ?? '',
      inventory: data.inventory,
      cart_limit: data.cart_limit,
      featured: data.featured ?? false,
      member_only: data.member_only ?? false,
      negotiable: data.negotiable ?? false,
      sort_order: data.sort_order ?? 0,
    }
  } catch {
    errorMessage.value = 'Product not found or failed to load.'
    product.value = null
  }
}

const fetchCategories = async () => {
  try {
    const data = await getCategories()
    categories.value = data
  } catch {
    // Handle error silently
  }
}

const handleSubmit = async () => {
  // Check for validation errors in details
  if (detailsEditor.value?.hasErrors()) {
    return
  }

  try {
    const categoryId = categories.value.find((cat) => cat.slug === editProduct.value.category)?.id

    const _updateData = {
      id: product.value.id,
      name: editProduct.value.name,
      price: editProduct.value.price,
      member_price: editProduct.value.member_price,
      borrow_only: editProduct.value.borrow_only,
      summary: editProduct.value.summary,
      description: editProduct.value.description || undefined,
      tax_code: editProduct.value.tax_code || undefined,
      details: editProduct.value.details,
      inventory: editProduct.value.inventory,
      cart_limit: editProduct.value.cart_limit || undefined,
      featured: editProduct.value.featured,
      member_only: editProduct.value.member_only,
      negotiable: editProduct.value.negotiable,
      sort_order: editProduct.value.sort_order,
      // Include category if one is selected
      ...(categoryId && { category: { id: categoryId } }),
    }

    await updateProduct(_updateData)

    // For now, just go back
    goBack()
  } catch {
    // Handle error silently
  }
}

const goBack = () => {
  router.back()
}

const handleDelete = async () => {
  try {
    await removeProduct(product.value.id)
    router.push('/admin/products')
  } catch {
    // Handle error silently
  }
}

const handleImageUploadSuccess = async (images) => {
  product.value.images.push(...images)
}

const handleImageDeleted = async (imgId) => {
  product.value.images = product.value.images.filter((img) => img.id !== imgId)
}

const handleImageUploadError = (_error) => {
  // Handle upload errors silently, consistent with other error handling in this component
}

onMounted(() => {
  fetchProduct()
  fetchCategories()
})
</script>

<style scoped>
.product-detail-container {
  max-width: 800px;
  margin: auto;
  padding: 20px;
  width: 100%;
  overflow-x: hidden;
}

.header {
  margin-bottom: 30px;
}

.header h1 {
  margin: 0;
  font-size: 24px;
  color: var(--text-color);
}

.error {
  text-align: center;
  padding: 40px;
  font-size: 16px;
  color: var(--muted-text-color);
}

.error {
  color: var(--error-color);
}

.edit-form {
  padding: 30px;
  border-radius: var(--control-radius);
}

.form-row {
  display: flex;
  gap: 15px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.form-row > * {
  flex: 1 1 calc(33.333% - 10px);
  min-width: 0;
}

.textarea-row {
  width: 100%;
  max-width: 100%;
  min-width: 0;
}

.details-editor {
  width: 100%;
  max-width: 100%;
  min-width: 0;
}

.checkbox-group {
  display: flex;
  gap: 20px;
  margin-top: 8px;
  margin-bottom: 20px;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font-size: 13px;
  color: var(--muted-text-color);
  margin: 0;
}

.checkbox-label input[type='checkbox'] {
  cursor: pointer;
  width: 18px;
  height: 18px;
}

.form-actions {
  display: flex;
  flex-direction: column;
  gap: 15px;
  margin-top: 30px;
}

@media (max-width: 768px) {
  .product-detail-container {
    padding: 10px;
  }

  .edit-form {
    padding: 15px;
  }

  .form-row {
    display: block;
  }

  .form-row > * {
    display: block;
    width: 100%;
    max-width: 100%;
    min-width: 0;
    margin-bottom: 15px;
  }

  .textarea-row {
    width: 100%;
    max-width: 100%;
    min-width: 0;
    overflow-x: hidden;
  }

  .details-editor {
    width: 100%;
    max-width: 100%;
    min-width: 0;
    overflow-x: auto;
  }

  .form-row > *:last-child {
    margin-bottom: 0;
  }

  .checkbox-group {
    flex-wrap: wrap;
    gap: 12px;
  }
}
</style>
