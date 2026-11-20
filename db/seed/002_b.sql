-- Seed data kabinet (Bagian B) dari WEB-HMDTIF/app/pages/departments.tsx dan cabinet.tsx
-- Catatan: URL ikon masih mengarah ke figma-alpha-api.s3.us-west-2.amazonaws.com dan bisa mati kapan saja.
-- Aman dijalankan berulang kali (idempotent) menggunakan UUID tetap dan ON CONFLICT.

-- 1. Lengkapi data 6 departments (UUID sesuai 000_core.up.sql)
INSERT INTO departments (id, slug, name, badge, description, icon_url, sort_order) VALUES
    (
        '10000000-0000-0000-0000-000000000001',
        'infokom',
        'Departemen Informasi dan Komunikasi (INFOKOM)',
        '2 BIDANG • MEDIA KREATIF & HUMAS',
        'Departemen Informasi dan Komunikasi (INFOKOM) berperan sebagai penyedia dan pengelola informasi dari HMDTIF melalui pengumpulan, penyaringan, dan penyebaran informasi secara efektif kepada seluruh mahasiswa DTIF dan masyarakat umum, serta manajemen seluruh media sosial resmi HMDTIF.',
        'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/82a9fb05-f645-4dd1-99f3-3077c7ee8569',
        1
    ),
    (
        '10000000-0000-0000-0000-000000000002',
        'advokesma',
        'Departemen Advokasi dan Kesejahteraan Mahasiswa (ADVOKESMA)',
        '2 BIDANG • ADVOKASI & KESEJAHTERAAN MAHASISWA',
        'Departemen ADVOKESMA berperan sebagai pusat pelayanan untuk meningkatkan fungsi advokasi serta kesejahteraan mahasiswa DTIF, menyediakan dukungan menyeluruh dalam aspek akademik maupun non-akademik guna menciptakan lingkungan perkuliahan yang kondusif.',
        'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/a6e19756-7836-4496-a192-26b56fc72ae6',
        2
    ),
    (
        '10000000-0000-0000-0000-000000000003',
        'psdm',
        'Departemen Pengembangan Sumber Daya Mahasiswa (PSDM)',
        '2 DIVISI • DIVISI HUMANIORA & DIVISI WIDYANTARA',
        'Departemen PSDM berfungsi sebagai sentra akselerasi kompetensi anggota HMDTIF yang berfokus pada pembentukan karakter kepemimpinan serta peningkatan hardskill dan softskill melalui integrasi Divisi Humaniora dan Divisi Widyantara guna mencetak SDM berdaya saing tinggi.',
        'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/d0c0f37d-a014-4249-beb1-00a28fca2cf2',
        3
    ),
    (
        '10000000-0000-0000-0000-000000000004',
        'bisnis',
        'Departemen Bisnis (Entrepreneurship & Partnership)',
        'ENTREPRENEURSHIP • FUNDRAISING & SPONSORSHIP',
        'Departemen Bisnis berfungsi sebagai sentra strategis pengembangan kompetensi kewirausahaan (entrepreneurship) bagi mahasiswa Teknik Informatika, yang mengintegrasikan fungsi fundraising organisasi dengan edukasi manajemen bisnis serta perluasan jejaring kemitraan.',
        'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/e42400aa-355b-458c-b19a-4e13593838de',
        4
    ),
    (
        '10000000-0000-0000-0000-000000000005',
        'pit',
        'Departemen Pengembangan Informasi dan Teknologi (PIT)',
        'AGILE SDLC • INFORMATION SYSTEMS & DIGITAL PLATFORM',
        'Pengembangan Informasi dan Teknologi (PIT) bertanggung jawab atas pengembangan sistem informasi, teknologi, dan media digital guna mendukung kegiatan serta kebutuhan HMDTIF dengan menerapkan pendekatan Software Development Life Cycle (SDLC) berbasis Agile yang iteratif dan fleksibel.',
        'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/c252373e-d0a2-4e04-b26f-aac999165030',
        5
    ),
    (
        '10000000-0000-0000-0000-000000000006',
        'senat',
        'Senat HMDTIF (Lembaga Legislatif Mahasiswa)',
        'LEGISLATIF • KONSTITUSI, ASPIRASI & PENGAWASAN',
        'Senat HMDTIF merupakan lembaga legislatif yang berperan strategis dalam memastikan arah gerak dan kualitas tata kelola organisasi, menjadi wadah mahasiswa untuk terlibat langsung dalam pengambilan keputusan, penghimpunan aspirasi, pengawasan program kerja, serta perumusan AD/ART dan GBHK.',
        'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/39c5ba50-ce83-41fd-a8d0-f8d06713eeb0',
        6
    )
ON CONFLICT (id) DO UPDATE SET
    name        = EXCLUDED.name,
    badge       = EXCLUDED.badge,
    description = EXCLUDED.description,
    icon_url    = EXCLUDED.icon_url,
    sort_order  = EXCLUDED.sort_order;

-- 2. Isi 12 staff (2 wakadiv x 6 departemen dari cabinet.tsx)
INSERT INTO staff (id, department_id, name, initials, position, batch_year, instagram, linkedin, photo_url, sort_order) VALUES
    -- INFOKOM
    ('20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', 'Vior Tekkom',   'VT', 'Wakadiv', NULL, NULL, NULL, NULL, 1),
    ('20000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000001', 'Nurdin Tekkom', 'NT', 'Wakadiv', NULL, NULL, NULL, NULL, 2),
    -- ADVOKESMA
    ('20000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000002', 'Lebron Tekkom', 'LT', 'Wakadiv', NULL, NULL, NULL, NULL, 1),
    ('20000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000002', 'Kobe TIF',      'KT', 'Wakadiv', NULL, NULL, NULL, NULL, 2),
    -- PSDM
    ('20000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000003', 'Adam Tekkom',   'AT', 'Wakadiv', NULL, NULL, NULL, NULL, 1),
    ('20000000-0000-0000-0000-000000000006', '10000000-0000-0000-0000-000000000003', 'Sigit Tekkom',  'ST', 'Wakadiv', NULL, NULL, NULL, NULL, 2),
    -- BISNIS
    ('20000000-0000-0000-0000-000000000007', '10000000-0000-0000-0000-000000000004', 'Zahra TIF',     'ZT', 'Wakadiv', NULL, NULL, NULL, NULL, 1),
    ('20000000-0000-0000-0000-000000000008', '10000000-0000-0000-0000-000000000004', 'Akup Tekkom',   'AT', 'Wakadiv', NULL, NULL, NULL, NULL, 2),
    -- PIT
    ('20000000-0000-0000-0000-000000000009', '10000000-0000-0000-0000-000000000005', 'Irving TIF',    'IT', 'Wakadiv', NULL, NULL, NULL, NULL, 1),
    ('20000000-0000-0000-0000-000000000010', '10000000-0000-0000-0000-000000000005', 'Kevint Tekkom', 'KT', 'Wakadiv', NULL, NULL, NULL, NULL, 2),
    -- SENAT
    ('20000000-0000-0000-0000-000000000011', '10000000-0000-0000-0000-000000000006', 'Johnson TIF',   'JT', 'Wakadiv', NULL, NULL, NULL, NULL, 1),
    ('20000000-0000-0000-0000-000000000012', '10000000-0000-0000-0000-000000000006', 'Russel Tekkom', 'RT', 'Wakadiv', NULL, NULL, NULL, NULL, 2)
ON CONFLICT (id) DO NOTHING;

-- 3. Isi 12 bidang (2 bidang x 6 departemen)
INSERT INTO bidang (id, department_id, title, sort_order) VALUES
    -- INFOKOM
    ('30000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', 'Fokus Kerja — Bidang Media Kreatif', 1),
    ('30000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000001', 'Fokus Kerja — Bidang Humas', 2),
    -- ADVOKESMA
    ('30000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000002', 'Fokus Kerja — Bidang Advokasi', 1),
    ('30000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000002', 'Fokus Kerja — Bidang Kesejahteraan Mahasiswa', 2),
    -- PSDM
    ('30000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000003', 'Fokus Kerja — Divisi Humaniora', 1),
    ('30000000-0000-0000-0000-000000000006', '10000000-0000-0000-0000-000000000003', 'Fokus Kerja — Divisi Widyantara', 2),
    -- BISNIS
    ('30000000-0000-0000-0000-000000000007', '10000000-0000-0000-0000-000000000004', 'Fokus Kerja — Entrepreneurship', 1),
    ('30000000-0000-0000-0000-000000000008', '10000000-0000-0000-0000-000000000004', 'Fokus Kerja — Fundraising & Sponsorship', 2),
    -- PIT
    ('30000000-0000-0000-0000-000000000009', '10000000-0000-0000-0000-000000000005', 'Fokus Kerja — Information Systems', 1),
    ('30000000-0000-0000-0000-000000000010', '10000000-0000-0000-0000-000000000005', 'Fokus Kerja — Digital Platform', 2),
    -- SENAT
    ('30000000-0000-0000-0000-000000000011', '10000000-0000-0000-0000-000000000006', 'Fokus Kerja — Konstitusi', 1),
    ('30000000-0000-0000-0000-000000000012', '10000000-0000-0000-0000-000000000006', 'Fokus Kerja — Aspirasi & Pengawasan', 2)
ON CONFLICT (id) DO NOTHING;

-- 4. Isi fokus_kerja (seluruh item fokus kerja dari departments.tsx)
INSERT INTO fokus_kerja (id, bidang_id, icon_url, text, sort_order) VALUES
    -- INFOKOM: Media Kreatif
    ('40000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/63db2e90-01c8-45e3-8244-fa9e977424d0', 'Bertanggung jawab dalam desain grafis.', 1),
    ('40000000-0000-0000-0000-000000000002', '30000000-0000-0000-0000-000000000001', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/c0d6bdfb-044a-4fa1-8c3a-832c9734d2b0', 'Bertanggung jawab dalam mendokumentasikan sebuah acara atau program kerja dari HMDTIF.', 2),
    ('40000000-0000-0000-0000-000000000003', '30000000-0000-0000-0000-000000000001', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/afb96e20-d075-444f-9a44-2fb6915cd6d7', 'Berkolaborasi bersama bidang HUMAS dalam pembuatan konten kreatif.', 3),
    -- INFOKOM: Humas
    ('40000000-0000-0000-0000-000000000004', '30000000-0000-0000-0000-000000000002', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/ef7c0870-4ae1-4aad-ba0d-99202c766fe8', 'Bertanggung jawab dalam mengatur semua media sosial resmi dari HMDTIF.', 1),
    ('40000000-0000-0000-0000-000000000005', '30000000-0000-0000-0000-000000000002', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/aaf3cffd-47aa-415d-86f7-3c51951e0622', 'Bertanggung jawab dalam pembuatan konten di berbagai platform, seperti TikTok, Instagram, LinkedIn, Spotify, dan YouTube.', 2),
    ('40000000-0000-0000-0000-000000000006', '30000000-0000-0000-0000-000000000002', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/9af4cfa7-73c2-4adc-bf0d-7875398d5223', 'Menjadi penghubung informasi dan komunikasi dalam skala internal dan eksternal dari HMDTIF.', 3),
    -- ADVOKESMA: Advokasi
    ('40000000-0000-0000-0000-000000000007', '30000000-0000-0000-0000-000000000003', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/63db2e90-01c8-45e3-8244-fa9e977424d0', 'Menjadi wadah aspirasi dan advokasi mahasiswa DTIF.', 1),
    ('40000000-0000-0000-0000-000000000008', '30000000-0000-0000-0000-000000000003', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/c0d6bdfb-044a-4fa1-8c3a-832c9734d2b0', 'Mendampingi mahasiswa dalam permasalahan akademik.', 2),
    -- ADVOKESMA: Kesejahteraan Mahasiswa
    ('40000000-0000-0000-0000-000000000009', '30000000-0000-0000-0000-000000000004', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/ef7c0870-4ae1-4aad-ba0d-99202c766fe8', 'Meningkatkan kesejahteraan mahasiswa DTIF melalui berbagai program.', 1),
    ('40000000-0000-0000-0000-000000000010', '30000000-0000-0000-0000-000000000004', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/aaf3cffd-47aa-415d-86f7-3c51951e0622', 'Menyediakan layanan konsultasi dan crisis center bagi mahasiswa.', 2),
    -- PSDM: Divisi Humaniora
    ('40000000-0000-0000-0000-000000000011', '30000000-0000-0000-0000-000000000005', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/63db2e90-01c8-45e3-8244-fa9e977424d0', 'Membangun karakter kepemimpinan dan softskill anggota HMDTIF.', 1),
    ('40000000-0000-0000-0000-000000000012', '30000000-0000-0000-0000-000000000005', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/c0d6bdfb-044a-4fa1-8c3a-832c9734d2b0', 'Menyelenggarakan kegiatan pengembangan diri dan leadership.', 2),
    -- PSDM: Divisi Widyantara
    ('40000000-0000-0000-0000-000000000013', '30000000-0000-0000-0000-000000000006', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/ef7c0870-4ae1-4aad-ba0d-99202c766fe8', 'Meningkatkan hardskill dan kompetensi teknis anggota HMDTIF.', 1),
    ('40000000-0000-0000-0000-000000000014', '30000000-0000-0000-0000-000000000006', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/aaf3cffd-47aa-415d-86f7-3c51951e0622', 'Mempersiapkan anggota untuk karir dan dunia industri.', 2),
    -- BISNIS: Entrepreneurship
    ('40000000-0000-0000-0000-000000000015', '30000000-0000-0000-0000-000000000007', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/63db2e90-01c8-45e3-8244-fa9e977424d0', 'Mengembangkan kompetensi kewirausahaan mahasiswa DTIF.', 1),
    ('40000000-0000-0000-0000-000000000016', '30000000-0000-0000-0000-000000000007', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/c0d6bdfb-044a-4fa1-8c3a-832c9734d2b0', 'Mengelola unit bisnis HMDTIF seperti Warung Informatika dan HMDTIF Wear.', 2),
    -- BISNIS: Fundraising & Sponsorship
    ('40000000-0000-0000-0000-000000000017', '30000000-0000-0000-0000-000000000008', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/ef7c0870-4ae1-4aad-ba0d-99202c766fe8', 'Mengelola kemitraan dan sponsorship untuk kegiatan HMDTIF.', 1),
    ('40000000-0000-0000-0000-000000000018', '30000000-0000-0000-0000-000000000008', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/aaf3cffd-47aa-415d-86f7-3c51951e0622', 'Membangun jejaring dengan industri dan perusahaan teknologi.', 2),
    -- PIT: Information Systems
    ('40000000-0000-0000-0000-000000000019', '30000000-0000-0000-0000-000000000009', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/63db2e90-01c8-45e3-8244-fa9e977424d0', 'Mengembangkan dan memelihara website resmi HMDTIF.', 1),
    ('40000000-0000-0000-0000-000000000020', '30000000-0000-0000-0000-000000000009', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/c0d6bdfb-044a-4fa1-8c3a-832c9734d2b0', 'Membangun sistem informasi internal untuk mendukung operasional HMDTIF.', 2),
    -- PIT: Digital Platform
    ('40000000-0000-0000-0000-000000000021', '30000000-0000-0000-0000-000000000010', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/ef7c0870-4ae1-4aad-ba0d-99202c766fe8', 'Mengelola platform digital dan media HMDTIF.', 1),
    ('40000000-0000-0000-0000-000000000022', '30000000-0000-0000-0000-000000000010', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/aaf3cffd-47aa-415d-86f7-3c51951e0622', 'Menerapkan Agile SDLC dalam setiap pengembangan produk teknologi.', 2),
    -- SENAT: Konstitusi
    ('40000000-0000-0000-0000-000000000023', '30000000-0000-0000-0000-000000000011', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/63db2e90-01c8-45e3-8244-fa9e977424d0', 'Merumuskan dan memperbarui AD/ART serta GBHK HMDTIF.', 1),
    ('40000000-0000-0000-0000-000000000024', '30000000-0000-0000-0000-000000000011', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/c0d6bdfb-044a-4fa1-8c3a-832c9734d2b0', 'Memastikan seluruh kegiatan organisasi sesuai dengan konstitusi.', 2),
    -- SENAT: Aspirasi & Pengawasan
    ('40000000-0000-0000-0000-000000000025', '30000000-0000-0000-0000-000000000012', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/ef7c0870-4ae1-4aad-ba0d-99202c766fe8', 'Menghimpun aspirasi mahasiswa DTIF untuk disampaikan ke kabinet.', 1),
    ('40000000-0000-0000-0000-000000000026', '30000000-0000-0000-0000-000000000012', 'https://figma-alpha-api.s3.us-west-2.amazonaws.com/images/aaf3cffd-47aa-415d-86f7-3c51951e0622', 'Mengawasi pelaksanaan program kerja kabinet.', 2)
ON CONFLICT (id) DO NOTHING;

-- 5. Isi 25 program_kerja dari departments.tsx
INSERT INTO program_kerja (id, department_id, bidang_id, name, sort_order) VALUES
    -- INFOKOM (8)
    ('50000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', NULL, 'Social Media Management', 1),
    ('50000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000001', NULL, 'ADA ADIT (Ada Apa Dengan IT)', 2),
    ('50000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000001', NULL, 'SILAT (Silaturahmi HMDTIF)', 3),
    ('50000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000001', NULL, 'KomaTitik Podcast', 4),
    ('50000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000001', NULL, 'Company Profile', 5),
    ('50000000-0000-0000-0000-000000000006', '10000000-0000-0000-0000-000000000001', NULL, 'Apresiasi Wisuda dan Arak-arakan', 6),
    ('50000000-0000-0000-0000-000000000007', '10000000-0000-0000-0000-000000000001', NULL, 'Media Partnership', 7),
    ('50000000-0000-0000-0000-000000000008', '10000000-0000-0000-0000-000000000001', NULL, 'Kabar Prestasi', 8),
    -- ADVOKESMA (5)
    ('50000000-0000-0000-0000-000000000009', '10000000-0000-0000-0000-000000000002', NULL, 'DISMIK KRS (Diskusi Akademik KRS)', 1),
    ('50000000-0000-0000-0000-000000000010', '10000000-0000-0000-0000-000000000002', NULL, 'ACE (Academic Completion and Excellence)', 2),
    ('50000000-0000-0000-0000-000000000011', '10000000-0000-0000-0000-000000000002', NULL, 'Echo Advo', 3),
    ('50000000-0000-0000-0000-000000000012', '10000000-0000-0000-0000-000000000002', NULL, 'CC KRS SA (Crisis Center KRS & SA)', 4),
    ('50000000-0000-0000-0000-000000000013', '10000000-0000-0000-0000-000000000002', NULL, '+4 Proker Lainnya', 5),
    -- PSDM (5)
    ('50000000-0000-0000-0000-000000000014', '10000000-0000-0000-0000-000000000003', NULL, 'ASA (Assemble Study Association)', 1),
    ('50000000-0000-0000-0000-000000000015', '10000000-0000-0000-0000-000000000003', NULL, 'MAGANG GO!', 2),
    ('50000000-0000-0000-0000-000000000016', '10000000-0000-0000-0000-000000000003', NULL, 'INFORCE (Informatics Career Excellence)', 3),
    ('50000000-0000-0000-0000-000000000017', '10000000-0000-0000-0000-000000000003', NULL, 'TEKRA (Technology & Creativity Arena)', 4),
    ('50000000-0000-0000-0000-000000000018', '10000000-0000-0000-0000-000000000003', NULL, '+4 Proker Lainnya', 5),
    -- BISNIS (3)
    ('50000000-0000-0000-0000-000000000019', '10000000-0000-0000-0000-000000000004', NULL, 'Warung Informatika', 1),
    ('50000000-0000-0000-0000-000000000020', '10000000-0000-0000-0000-000000000004', NULL, 'HMDTIF Wear', 2),
    ('50000000-0000-0000-0000-000000000021', '10000000-0000-0000-0000-000000000004', NULL, 'Informatics Partnership and Sponsorship', 3),
    -- PIT (1)
    ('50000000-0000-0000-0000-000000000022', '10000000-0000-0000-0000-000000000005', NULL, 'Pemeliharaan dan Optimalisasi Website (hmdtif.filkom.ub.ac.id)', 1),
    -- SENAT (3)
    ('50000000-0000-0000-0000-000000000023', '10000000-0000-0000-0000-000000000006', NULL, 'Musyawarah HMDTIF', 1),
    ('50000000-0000-0000-0000-000000000024', '10000000-0000-0000-0000-000000000006', NULL, 'Evaluasi Triwulan', 2),
    ('50000000-0000-0000-0000-000000000025', '10000000-0000-0000-0000-000000000006', NULL, 'Rapat Besar', 3)
ON CONFLICT (id) DO NOTHING;