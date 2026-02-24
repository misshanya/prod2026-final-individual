package compositor

import (
	"context"
	"net/http"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/middleware"
	v1 "prod3-2026/internal/transport/http/v1"
	"prod3-2026/internal/transport/http/v1/decision"
	"prod3-2026/internal/transport/http/v1/events"
	"prod3-2026/internal/transport/http/v1/experiments"
	"prod3-2026/internal/transport/http/v1/flags"
	"prod3-2026/internal/transport/http/v1/guardrails"
	"prod3-2026/internal/transport/http/v1/learnings"
	"prod3-2026/internal/transport/http/v1/metrics"
	"prod3-2026/internal/transport/http/v1/notifications"
	"prod3-2026/internal/transport/http/v1/users"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
)

type readinessService interface {
	IsReady(ctx context.Context) bool
}

type Compositor struct {
	users            *users.Handler
	flags            *flags.Handler
	experiments      *experiments.Handler
	decision         *decision.Handler
	events           *events.Handler
	metrics          *metrics.Handler
	guardrails       *guardrails.Handler
	notifications    *notifications.Handler
	learnings        *learnings.Handler
	readinessService readinessService
}

func New(
	users *users.Handler,
	flags *flags.Handler,
	experiments *experiments.Handler,
	decision *decision.Handler,
	events *events.Handler,
	metrics *metrics.Handler,
	guardrails *guardrails.Handler,
	notifications *notifications.Handler,
	learnings *learnings.Handler,
	readinessService readinessService,
) *Compositor {
	return &Compositor{
		users:            users,
		flags:            flags,
		experiments:      experiments,
		decision:         decision,
		events:           events,
		metrics:          metrics,
		guardrails:       guardrails,
		notifications:    notifications,
		learnings:        learnings,
		readinessService: readinessService,
	}
}

// Health

func (c *Compositor) GetHealth(ctx echo.Context) error {
	return ctx.String(http.StatusOK, "PROOOOOD")
}

func (c *Compositor) GetReady(ctx echo.Context) error {
	if !c.readinessService.IsReady(ctx.Request().Context()) {
		return ctx.NoContent(http.StatusServiceUnavailable)
	}
	return ctx.NoContent(http.StatusOK)
}

// Auth

func (c *Compositor) PostAuthLogin(ctx echo.Context) error {
	return c.users.Login(ctx)
}

// Users

func (c *Compositor) GetUsers(ctx echo.Context, params v1.GetUsersParams) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.users.ListUsers(ctx, params)
}

func (c *Compositor) PostUsers(ctx echo.Context) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.users.CreateUser(ctx)
}

func (c *Compositor) GetUsersId(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleViewer); err != nil {
		return err
	}
	return c.users.GetUser(ctx, id)
}

func (c *Compositor) GetUsersMe(ctx echo.Context) error {
	return c.users.GetMe(ctx)
}

func (c *Compositor) PutUsersId(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.users.UpdateUser(ctx, id)
}

func (c *Compositor) DeleteUsersId(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.users.DeleteUser(ctx, id)
}

func (c *Compositor) PutUsersMe(ctx echo.Context) error {
	return c.users.UpdateMe(ctx)
}

// Experimenters and experiments

func (c *Compositor) GetExperimentersId(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.users.GetExperimenter(ctx, id)
}

func (c *Compositor) PostExperimentersIdMinApprovals(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.experiments.SetMinApprovals(ctx, id)
}

func (c *Compositor) GetExperiments(ctx echo.Context, params v1.GetExperimentsParams) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleApprover, models.UserRoleExperimenter, models.UserRoleViewer); err != nil {
		return err
	}
	return c.experiments.List(ctx, params)
}

func (c *Compositor) GetExperimentsId(ctx echo.Context, id uuid.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleApprover, models.UserRoleExperimenter, models.UserRoleViewer); err != nil {
		return err
	}
	return c.experiments.GetById(ctx, id)
}

func (c *Compositor) PostExperiments(ctx echo.Context) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter); err != nil {
		return err
	}
	return c.experiments.Create(ctx)
}

func (c *Compositor) PutExperimentsId(ctx echo.Context, id uuid.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter); err != nil {
		return err
	}
	return c.experiments.Update(ctx, id)
}

func (c *Compositor) GetExperimentsIdVersions(ctx echo.Context, id types.UUID, params v1.GetExperimentsIdVersionsParams) error {
	return c.experiments.GetExperimentVersions(ctx, id, params)
}

func (c *Compositor) PostExperimentersIdApprovers(ctx echo.Context, id uuid.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.experiments.AddApprover(ctx, id)
}

func (c *Compositor) DeleteExperimentersIdApproversApproverId(ctx echo.Context, id, approverId uuid.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.experiments.RemoveApprover(ctx, id, approverId)
}

func (c *Compositor) PostExperimentsIdReview(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter); err != nil {
		return err
	}
	return c.experiments.Review(ctx, id)
}

func (c *Compositor) PostExperimentsIdApprove(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleApprover); err != nil {
		return err
	}
	return c.experiments.Approve(ctx, id)
}

func (c *Compositor) PostExperimentsIdReject(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleApprover); err != nil {
		return err
	}
	return c.experiments.Reject(ctx, id)
}

func (c *Compositor) PostExperimentsIdStart(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter); err != nil {
		return err
	}
	return c.experiments.Start(ctx, id)
}

func (c *Compositor) PostExperimentsIdPause(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter); err != nil {
		return err
	}
	return c.experiments.Pause(ctx, id)
}

func (c *Compositor) PostExperimentsIdStop(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter); err != nil {
		return err
	}
	return c.experiments.Finish(ctx, id)
}

func (c *Compositor) PostExperimentsIdArchive(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.experiments.Archive(ctx, id)
}

// Flags

func (c *Compositor) GetFlags(ctx echo.Context, params v1.GetFlagsParams) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleApprover, models.UserRoleExperimenter, models.UserRoleViewer); err != nil {
		return err
	}
	return c.flags.ListFlags(ctx, params)
}

func (c *Compositor) PostFlags(ctx echo.Context) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.flags.CreateFlag(ctx)
}

func (c *Compositor) GetFlagsKey(ctx echo.Context, key string) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleApprover, models.UserRoleExperimenter, models.UserRoleViewer); err != nil {
		return err
	}
	return c.flags.GetFlag(ctx, key)
}

func (c *Compositor) PatchFlagsKey(ctx echo.Context, key string) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.flags.PatchFlagsKey(ctx, key)
}

func (c *Compositor) DeleteFlagsKey(ctx echo.Context, key string) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.flags.DeleteFlagsKey(ctx, key)
}

// Reports

func (c *Compositor) GetExperimentsIdReports(ctx echo.Context, id uuid.UUID, params v1.GetExperimentsIdReportsParams) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter); err != nil {
		return err
	}
	return c.experiments.GetReport(ctx, id, params)
}

// Decide & Events

func (c *Compositor) PostDecide(ctx echo.Context) error {
	return c.decision.Decide(ctx)
}

func (c *Compositor) PostEvents(ctx echo.Context) error {
	return c.events.SendEvent(ctx)
}

func (c *Compositor) PostEventsTypes(ctx echo.Context) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.events.CreateNewType(ctx)
}

func (c *Compositor) GetEventsTypes(ctx echo.Context, params v1.GetEventsTypesParams) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleViewer); err != nil {
		return err
	}
	return c.events.ListTypes(ctx, params)
}

func (c *Compositor) DeleteEventsTypesName(ctx echo.Context, name string) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.events.DeleteType(ctx, name)
}

// Metrics

func (c *Compositor) PostMetrics(ctx echo.Context) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.metrics.Create(ctx)
}
func (c *Compositor) GetMetrics(ctx echo.Context, params v1.GetMetricsParams) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter, models.UserRoleApprover, models.UserRoleViewer); err != nil {
		return err
	}
	return c.metrics.List(ctx, params)
}

func (c *Compositor) GetMetricsId(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter, models.UserRoleApprover, models.UserRoleViewer); err != nil {
		return err
	}
	return c.metrics.Get(ctx, id)
}

func (c *Compositor) DeleteMetricsId(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.metrics.Delete(ctx, id)
}

// Guardrails

func (c *Compositor) PostExperimentsExperimentIdGuardrails(ctx echo.Context, expId types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter); err != nil {
		return err
	}
	return c.guardrails.Create(ctx, expId)
}

func (c *Compositor) GetExperimentsExperimentIdGuardrails(ctx echo.Context, experimentId types.UUID, params v1.GetExperimentsExperimentIdGuardrailsParams) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin, models.UserRoleExperimenter, models.UserRoleApprover, models.UserRoleViewer); err != nil {
		return err
	}
	return c.guardrails.ListGuardrailsByExperiment(ctx, experimentId, params)
}

func (c *Compositor) DeleteExperimentsExperimentIdGuardrailsId(ctx echo.Context, expId, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.guardrails.Delete(ctx, id)
}

func (c *Compositor) GetExperimentsExperimentIdGuardrailsLogs(ctx echo.Context, experimentId types.UUID, params v1.GetExperimentsExperimentIdGuardrailsLogsParams) error {
	return c.guardrails.ListGuardrailsLogsByExperiment(ctx, experimentId, params)
}

// Notifications

func (c *Compositor) PostNotificationsChannels(ctx echo.Context) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.notifications.CreateChannel(ctx)
}

func (c *Compositor) GetNotificationsChannels(ctx echo.Context, params v1.GetNotificationsChannelsParams) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.notifications.ListChannels(ctx, params)
}

func (c *Compositor) DeleteNotificationsChannelsId(ctx echo.Context, id types.UUID) error {
	if err := middleware.EnsureRole(ctx, models.UserRoleAdmin); err != nil {
		return err
	}
	return c.notifications.DeleteChannel(ctx, id)
}

// Learnings

func (c *Compositor) GetExperimentsIdLearnings(ctx echo.Context, id types.UUID) error {
	return c.learnings.GetByExperiment(ctx, id)
}

func (c *Compositor) GetLearnings(ctx echo.Context, params v1.GetLearningsParams) error {
	return c.learnings.Search(ctx, params)
}

func (c *Compositor) GetLearningsSimilar(ctx echo.Context, params v1.GetLearningsSimilarParams) error {
	return c.learnings.GetSimilar(ctx, params)
}
