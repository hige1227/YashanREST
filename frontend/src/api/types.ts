// API response types - UPPERCASE keys match YashanDB driver output
export interface Region { ID: number; NAME: string; CODE: string; CREATED_AT: string }
export interface Customer { ID: number; NAME: string; PHONE: string; ADDRESS: string }
export interface Product { ID: number; NAME: string; CATEGORY_ID: number; BRAND_ID: number; PRICE: number; WEIGHT_KG: number; STOCK: number }
export interface Order { ID: number; CUSTOMER_ID: number; TOTAL_AMOUNT: number; STATUS: string; SHIPPING_ADDR: string; NOTES: string; CREATED_AT: string }

export interface OrderDetail {
  ORDER_ID: number; CUSTOMER_NAME: string; CUSTOMER_PHONE: string
  PRODUCT_NAME: string; QUANTITY: number; UNIT_PRICE: number
  SUBTOTAL: number; STATUS: string; CREATED_AT: string
}

export interface MonthlySale { MONTH: string; CATEGORY: string; TOTAL_AMOUNT: number; TOTAL_QUANTITY: number }
export interface ProductRanking { PRODUCT_NAME: string; CATEGORY: string; TOTAL_SOLD: number; TOTAL_REVENUE: number }
