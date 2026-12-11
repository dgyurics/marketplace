import type { Category } from './category'

export type ProductStatus = 'draft' | 'published' | 'archived'

export interface Product {
  id: string
  name: string
  status?: ProductStatus
  price: number
  member_price?: number
  borrow_only?: boolean
  summary?: string
  description?: string
  details: Record<string, unknown>
  images: Image[]
  inventory: number
  category?: Category
  featured: boolean
  member_only: boolean
  negotiable: boolean
  sort_order?: number
  tax_code?: string
  cart_limit?: number
  created_at?: string
  updated_at?: string
}

export type SortBy = 'price' | 'popularity' | 'newest'

export interface ProductFilters {
  categories?: string[]
  sortBy?: SortBy
  inStock?: boolean
  featured?: boolean
  page?: number
  limit?: number
}

export interface CreateProductRequest {
  summary?: string
  name: string
  status?: ProductStatus
  price: number
  member_price?: number
  details: Record<string, unknown>
  description: string
  tax_code?: string
  category?: {}
}

type RequireOnly<T, K extends keyof T> = Partial<T> & Pick<T, K>

export type UpdateProductRequest = RequireOnly<Product, 'id'>

export type ImageType = 'hero' | 'thumbnail' | 'gallery'

export interface Image {
  id: string
  product_id: string
  created_at: string
  updated_at: string
  url: string
  type: ImageType
  alt_text?: string | null
}

export interface CartItem {
  quantity: number
  product: Product
}

// used by assistant to auto-fill fields
// when creating a new product
export interface ProductFields {
  name: string
  summary: string
  description: string
  details: Record<string, string>
}
