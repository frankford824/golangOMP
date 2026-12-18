package domain

type AuditOwnerResult struct {
	TaskID int64 `json:"task_id"`
}

// Audit administration requires an assignment grant from the administrator
// role itself. A separate designer grant cannot broaden its scope.
func CanManageAuditOwner(actor RequestActor, subject TaskAccessSubject) bool {
	if actor.ID <= 0 || actor.EffectiveAccess == nil {
		return false
	}
	access := *actor.EffectiveAccess
	access.Sources = nil
	for _, src := range actor.EffectiveAccess.Sources {
		if src.RoleCode == "super_admin" || src.RoleCode == "department_admin" {
			access.Sources = append(access.Sources, src)
		}
	}
	actor.EffectiveAccess = &access
	return EffectiveAccessAllowsTask(actor, PermissionTaskAssign, subject) || EffectiveAccessAllowsTask(actor, PermissionTaskReassign, subject)
}

func OwnsAudit(actorID int64, handler *int64) bool {
	return actorID > 0 && handler != nil && *handler == actorID
}
