-- +goose Up
-- Data saja: kategori dan komunitas kampus tambahan. Aman dijalankan ulang (ON CONFLICT DO NOTHING).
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
INSERT INTO "Community" ("id", "name", "location", "createdAt") VALUES
  ('com_23246b19510e2c18dac5', 'Universitas Indonesia', 'Depok', CURRENT_TIMESTAMP),
  ('com_6da9ab7d796b399c804d', 'Universitas Gadjah Mada', 'Yogyakarta', CURRENT_TIMESTAMP),
  ('com_2d01536c50326f8b1004', 'Institut Teknologi Bandung', 'Bandung', CURRENT_TIMESTAMP),
  ('com_9fee4eca8227fa5700ed', 'Institut Teknologi Sepuluh Nopember', 'Surabaya', CURRENT_TIMESTAMP),
  ('com_7942fc32ff14496dbe25', 'Universitas Airlangga', 'Surabaya', CURRENT_TIMESTAMP),
  ('com_0ae0370e7e2232975fa8', 'Universitas Brawijaya', 'Malang', CURRENT_TIMESTAMP),
  ('com_17bbaf960b97bbe17fc5', 'Universitas Diponegoro', 'Semarang', CURRENT_TIMESTAMP),
  ('com_5d30d6a18d19362d5454', 'Universitas Padjadjaran', 'Bandung', CURRENT_TIMESTAMP),
  ('com_2de2e2bea85b125e3ba9', 'Institut Pertanian Bogor', 'Bogor', CURRENT_TIMESTAMP),
  ('com_2d8756fe4f58998b3a70', 'Universitas Hasanuddin', 'Makassar', CURRENT_TIMESTAMP),
  ('com_b9e908671bed8a87ebf6', 'Universitas Sumatera Utara', 'Medan', CURRENT_TIMESTAMP),
  ('com_c191c4051b996c3b109c', 'Universitas Negeri Surabaya', 'Surabaya', CURRENT_TIMESTAMP),
  ('com_8da5c717b9cbefde2ff5', 'Universitas Negeri Yogyakarta', 'Yogyakarta', CURRENT_TIMESTAMP),
  ('com_74b231847233e42757b6', 'Universitas Sebelas Maret', 'Surakarta', CURRENT_TIMESTAMP),
  ('com_8365a886cf8ae156e66b', 'Universitas Kristen Petra', 'Surabaya', CURRENT_TIMESTAMP),
  ('com_92ed86751a69e75e5608', 'Universitas Surabaya', 'Surabaya', CURRENT_TIMESTAMP),
  ('com_7ec868ab0c7cca06e4a9', 'Universitas Katolik Widya Mandala Surabaya', 'Surabaya', CURRENT_TIMESTAMP),
  ('com_ccf4531406382e4987e3', 'UPN Veteran Jawa Timur', 'Surabaya', CURRENT_TIMESTAMP),
  ('com_fa9312034e8e31af80e1', 'Universitas Bina Nusantara', 'Jakarta', CURRENT_TIMESTAMP),
  ('com_558179e33d2a3cd02e6e', 'Telkom University', 'Bandung', CURRENT_TIMESTAMP),
  ('com_de3fb9c27ccf5f19d80e', 'Universitas Atma Jaya Yogyakarta', 'Yogyakarta', CURRENT_TIMESTAMP),
  ('com_fb94c9feefa205a28535', 'Universitas Sanata Dharma', 'Yogyakarta', CURRENT_TIMESTAMP),
  ('com_671b4a8220850ce03809', 'Universitas Trisakti', 'Jakarta', CURRENT_TIMESTAMP),
  ('com_00c1bf30e2edc9b29a21', 'Universitas Jember', 'Jember', CURRENT_TIMESTAMP),
  ('com_260c5b075b42b6cc03d6', 'Universitas Andalas', 'Padang', CURRENT_TIMESTAMP)
ON CONFLICT ("name") DO NOTHING;

INSERT INTO "CommunityDomain" ("id", "communityId", "emailDomain")
SELECT v.id, v.cid, v.dom FROM (VALUES
  ('dom_92caacc32bcb7ada8877', 'com_23246b19510e2c18dac5', 'ui.ac.id'),
  ('dom_e787eebd3cec84f08c98', 'com_6da9ab7d796b399c804d', 'ugm.ac.id'),
  ('dom_0cff83004ae936af0d2d', 'com_2d01536c50326f8b1004', 'itb.ac.id'),
  ('dom_81b471a88c9747d902b5', 'com_9fee4eca8227fa5700ed', 'its.ac.id'),
  ('dom_eb1eb8ed8f53f39a6a98', 'com_7942fc32ff14496dbe25', 'unair.ac.id'),
  ('dom_52481e5c587d1c775edd', 'com_0ae0370e7e2232975fa8', 'ub.ac.id'),
  ('dom_ae91a389e79d6e6f91c1', 'com_17bbaf960b97bbe17fc5', 'undip.ac.id'),
  ('dom_af8ddf09d607de5a0c24', 'com_5d30d6a18d19362d5454', 'unpad.ac.id'),
  ('dom_05efe5f1bdb5f82b4f21', 'com_2de2e2bea85b125e3ba9', 'ipb.ac.id'),
  ('dom_71f1f4a202388b1368c7', 'com_2d8756fe4f58998b3a70', 'unhas.ac.id'),
  ('dom_d18cab7600678c5c1b4c', 'com_b9e908671bed8a87ebf6', 'usu.ac.id'),
  ('dom_d62e2dfe29321645f78f', 'com_c191c4051b996c3b109c', 'unesa.ac.id'),
  ('dom_179cb3163889bd444f5b', 'com_8da5c717b9cbefde2ff5', 'uny.ac.id'),
  ('dom_4d218974d77daeb2a93a', 'com_74b231847233e42757b6', 'uns.ac.id'),
  ('dom_5a7d20a0633082519c60', 'com_8365a886cf8ae156e66b', 'petra.ac.id'),
  ('dom_7d8e786c89ed1fb96ca4', 'com_92ed86751a69e75e5608', 'ubaya.ac.id'),
  ('dom_9ae7b2cb0836c8c8bfe0', 'com_7ec868ab0c7cca06e4a9', 'ukwms.ac.id'),
  ('dom_04845c35c594c638bd56', 'com_ccf4531406382e4987e3', 'upnjatim.ac.id'),
  ('dom_1663dbe0bf2b474ac2d2', 'com_fa9312034e8e31af80e1', 'binus.ac.id'),
  ('dom_903fc0c8b80234a93f41', 'com_558179e33d2a3cd02e6e', 'telkomuniversity.ac.id'),
  ('dom_ae70cd292aa9aae15997', 'com_de3fb9c27ccf5f19d80e', 'uajy.ac.id'),
  ('dom_6069d358f4b704036762', 'com_fb94c9feefa205a28535', 'usd.ac.id'),
  ('dom_daa0c030ce2a4fa0b23d', 'com_671b4a8220850ce03809', 'trisakti.ac.id'),
  ('dom_e69c471b116be1044e7e', 'com_00c1bf30e2edc9b29a21', 'unej.ac.id'),
  ('dom_1031f24ccf5ca773fc0b', 'com_260c5b075b42b6cc03d6', 'unand.ac.id')
) AS v(id, cid, dom)
WHERE EXISTS (SELECT 1 FROM "Community" c WHERE c.id = v.cid)
ON CONFLICT ("emailDomain") DO NOTHING;

-- +goose Down
SELECT 1;
