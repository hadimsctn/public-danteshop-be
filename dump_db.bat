@echo off
echo [DanteShop] Dumping database schema and data...
docker exec -i danteshop-postgres pg_dump -U postgres -d danteshop > migrations\danteshop_uat.sql
docker exec -i danteshop-postgres pg_dump -U postgres -s -d danteshop > migrations\danteshop.sql
echo [DanteShop] Dumps generated successfully in danteshop-be/migrations/
