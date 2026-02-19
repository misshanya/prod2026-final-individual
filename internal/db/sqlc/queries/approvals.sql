-- name: IsApproverAssigned :one
SELECT EXISTS (
    SELECT 1
    FROM approver_assignments
    WHERE experimenter_id = @owner_id::uuid
        AND approver_id = @approver_id::uuid
);

-- name: GetMinApprovalsRequired :one
SELECT coalesce(
       (
           SELECT min_approvals
           FROM approval_settings
           WHERE user_id = $1
       ), 1
)::int;

-- name: SetMinApprovalsRequired :exec
INSERT INTO approval_settings (user_id, min_approvals)
VALUES ($1, $2)
ON CONFLICT (user_id)
    DO UPDATE SET
    min_approvals = EXCLUDED.min_approvals;

-- name: AddApprovalVote :exec
INSERT INTO experiment_approvals (experiment_id, approver_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: CountApprovals :one
SELECT count(*)::int
FROM experiment_approvals
WHERE experiment_id = $1;

-- name: ResetApprovals :exec
-- сброс голосов для повтороного ревью
DELETE FROM experiment_approvals
WHERE experiment_id = $1;

-- name: AddApprover :exec
INSERT INTO approver_assignments (experimenter_id, approver_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveApprover :exec
DELETE FROM approver_assignments
WHERE experimenter_id = @experimenter_id::uuid
AND approver_id = @approver_id::uuid;

-- name: GetApprovers :many
SELECT approver_id FROM approver_assignments
WHERE experimenter_id = $1;
