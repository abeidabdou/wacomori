export type Product = {
  uuid: string;
  name: string;
  description: string;
  price: number;
  subcategory?: string[];
  sizes?: string[];
  colors?: string[];
  image_file_id?: string;
  image_file_ids?: string[];
  seller_uuid?: string;
  status?: string;
  image_url?: string;
  image_urls?: string[];
};
