-- Data saja, tidak mengubah skema: menambah kategori produk. Aman dijalankan ulang dan tidak menimpa kategori yang sudah ada.
INSERT INTO "Category" ("id", "name") VALUES
  ('cat_a47f6c31fa83b0a5dcd6', 'Elektronik'),
  ('cat_2fe736be554b361be713', 'Buku'),
  ('cat_b21f4979a1dd11760fe2', 'Fesyen'),
  ('cat_dd44bd03fe1d68b201ab', 'Perlengkapan kos'),
  ('cat_124ad3c14b164a567071', 'Alat tulis'),
  ('cat_a9178852a7508f8bd06c', 'Perlengkapan kuliah'),
  ('cat_7f368d0db6a23e8a9591', 'Laptop dan aksesori'),
  ('cat_82b4b72986bf51d76396', 'Handphone dan aksesori'),
  ('cat_b5f53e9f97951c8d82c2', 'Pakaian pria'),
  ('cat_aefeaf723b07bb69784a', 'Pakaian wanita'),
  ('cat_7d9de043cd34ee793df9', 'Sepatu dan tas'),
  ('cat_7126a2790430f1e957cc', 'Almamater dan seragam'),
  ('cat_55460286fd6d68bd15fc', 'Makanan dan minuman'),
  ('cat_adf70b7f9b5de42d8a94', 'Kesehatan dan kecantikan'),
  ('cat_4f1e289fa8d75c15144a', 'Olahraga'),
  ('cat_f0992144bc6a349f498a', 'Hobi dan musik'),
  ('cat_dad47d8db3f444a44a96', 'Alat dapur'),
  ('cat_5db359a2d51ecab63c4e', 'Furnitur'),
  ('cat_29bf0e6b53b6b04ef13b', 'Kendaraan dan aksesori'),
  ('cat_1008e271002cf0a3bd93', 'Tiket dan voucher'),
  ('cat_3872e7f15905573eab74', 'Lainnya')
ON CONFLICT ("name") DO NOTHING;
