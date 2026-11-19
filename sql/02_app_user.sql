CREATE ROLE autoservice_app LOGIN PASSWORD 'ВАШ_ПАРОЛЬ';
GRANT CONNECT ON DATABASE car_service TO autoservice_app;
GRANT USAGE ON SCHEMA public TO autoservice_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO autoservice_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO autoservice_app;
GRANT EXECUTE ON ALL ROUTINES IN SCHEMA public TO autoservice_app;
