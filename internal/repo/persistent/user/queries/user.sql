-- name: FindByCredentials :one
SELECT u.user_id, (u.surname || ' ' || u.first_name || coalesce(' ' || u.patronymic, ''))::text AS full_name, r.title AS role
FROM app_user u JOIN role r ON r.role_id = u.role_id
WHERE u.login = $1 AND u.password = $2;
