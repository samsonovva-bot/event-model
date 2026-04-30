SELECT id, name, unit, package_quantity, package_price, current_price, product_url
FROM ingredients
ORDER BY id DESC
LIMIT 5;