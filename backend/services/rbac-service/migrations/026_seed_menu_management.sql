-- Menu Manajemen Menu (module core): ubah nama, ikon, urutan, dan status aktif
-- menu serta nama dan urutan module. Struktur menu berlaku GLOBAL untuk semua
-- company, jadi izinnya hanya untuk Super Admin -- tidak seperti menu admin
-- lain yang juga dipegang Company Admin. Tanpa grant ke role lain sengaja:
-- company_admin yang mengubah menu akan mengubah tampilan company lain.

INSERT INTO menus (module_id, code, name, path, icon, sort_order)
SELECT id, 'menu_management', 'Menu Management', '/admin/menus', 'bi-list-nested', 70
FROM modules WHERE code = 'core';

INSERT INTO role_menu_permissions (role_id, menu_id, can_view, can_create, can_update, can_delete, can_approve, can_export)
SELECT r.id, m.id, TRUE, TRUE, TRUE, TRUE, TRUE, TRUE
FROM roles r, menus m
WHERE r.code = 'super_admin' AND m.code = 'menu_management';
