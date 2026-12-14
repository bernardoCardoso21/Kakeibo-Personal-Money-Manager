-- name: ListGoals :many
SELECT sqlc.embed(g), COALESCE(SUM(c.amount_cents), 0)::BIGINT AS saved_cents
FROM savings_goals g
LEFT JOIN goal_contributions c ON c.goal_id = g.id
WHERE g.user_id = sqlc.arg(user_id)
  AND (sqlc.arg(include_archived)::boolean OR g.archived_at IS NULL)
GROUP BY g.id
ORDER BY g.created_at, g.id;

-- name: GetGoal :one
SELECT sqlc.embed(g), COALESCE(SUM(c.amount_cents), 0)::BIGINT AS saved_cents
FROM savings_goals g
LEFT JOIN goal_contributions c ON c.goal_id = g.id
WHERE g.user_id = sqlc.arg(user_id) AND g.id = sqlc.arg(id)
GROUP BY g.id;

-- name: LockGoal :one
SELECT * FROM savings_goals
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: GoalSaved :one
SELECT COALESCE(SUM(amount_cents), 0)::BIGINT
FROM goal_contributions
WHERE goal_id = sqlc.arg(goal_id);

-- name: CreateGoal :one
INSERT INTO savings_goals (user_id, name, target_cents, deadline, color, icon)
VALUES (sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(target_cents), sqlc.narg(deadline),
        COALESCE(sqlc.narg(color)::text, '#64748b'), COALESCE(sqlc.narg(icon)::text, 'piggy-bank'))
RETURNING id;

-- name: UpdateGoal :execrows
UPDATE savings_goals
SET name         = COALESCE(sqlc.narg(name)::text, name),
    target_cents = COALESCE(sqlc.narg(target_cents)::bigint, target_cents),
    deadline     = CASE WHEN sqlc.arg(set_deadline)::boolean THEN sqlc.narg(deadline)::date ELSE deadline END,
    color        = COALESCE(sqlc.narg(color)::text, color),
    icon         = COALESCE(sqlc.narg(icon)::text, icon),
    archived_at  = CASE
                       WHEN sqlc.narg(archived)::boolean IS NULL THEN archived_at
                       WHEN sqlc.narg(archived)::boolean THEN COALESCE(archived_at, now())
                   END,
    updated_at   = now()
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: DeleteGoal :execrows
DELETE FROM savings_goals
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: ListContributions :many
SELECT * FROM goal_contributions
WHERE goal_id = sqlc.arg(goal_id)
ORDER BY date DESC, created_at DESC, id DESC;

-- name: CreateContribution :one
INSERT INTO goal_contributions (goal_id, amount_cents, date, note)
VALUES (sqlc.arg(goal_id), sqlc.arg(amount_cents), sqlc.arg(date), sqlc.narg(note))
RETURNING *;

-- name: GetContribution :one
SELECT * FROM goal_contributions
WHERE goal_id = sqlc.arg(goal_id) AND id = sqlc.arg(id);

-- name: DeleteContribution :execrows
DELETE FROM goal_contributions
WHERE goal_id = sqlc.arg(goal_id) AND id = sqlc.arg(id);

-- name: AllocatedToGoals :one
SELECT COALESCE(SUM(c.amount_cents), 0)::BIGINT
FROM goal_contributions c
JOIN savings_goals g ON g.id = c.goal_id
WHERE g.user_id = sqlc.arg(user_id);
