package experiments

import (
	"context"
	"prod3-2026/internal/models"
	"time"

	"github.com/google/uuid"
)

type repo interface {
	CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, targeting *string, variants []models.Variant, ownerId uuid.UUID, metrics []models.ExperimentMetricBind) (*models.Experiment, error)
	GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error)
	ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error)
	CreateNewVersion(ctx context.Context, parentID uuid.UUID, name *string, traffic *int16, targeting *string, variants *[]models.Variant, metrics *[]models.ExperimentMetricBind) (*models.Experiment, error)
	UpdateExperimentStatus(ctx context.Context, id uuid.UUID, status models.ExperimentStatus) (*models.Experiment, error)
	DeleteExperiment(ctx context.Context, id uuid.UUID) error
	IsApproverAssigned(ctx context.Context, approverId, ownerId uuid.UUID) (bool, error)
	AddApprovalVote(ctx context.Context, id uuid.UUID, approverId uuid.UUID, ownerId uuid.UUID) (*models.ExperimentStatus, error)
	LogExperimentAction(ctx context.Context, experimentID uuid.UUID, userID uuid.UUID, action string, comment *string) error
	AddApprover(ctx context.Context, experimenterID, approverID uuid.UUID) error
	SetMinApprovalsRequired(ctx context.Context, id uuid.UUID, minApprovals int) error
	RemoveApprover(ctx context.Context, experimenterId, approverId uuid.UUID) error
	FinishExperiment(ctx context.Context, id uuid.UUID, result models.ExperimentResult, comment string) (*models.Experiment, error)
	GetActiveExperimentsCount(ctx context.Context, flagKey string, expID uuid.UUID) (int64, error)
	GetMetricsDefs(ctx context.Context, expID uuid.UUID) ([]models.MetricDef, error)
	GetVariantStats(ctx context.Context, expID uuid.UUID, metricName string, from, to time.Time) ([]models.VariantStat, error)
	GetVariant(ctx context.Context, variantID uuid.UUID) (*models.Variant, error)
	GetExperimentVersions(ctx context.Context, expID uuid.UUID, limit, offset int32) ([]models.Experiment, error)
}

type transactor interface {
	RunInTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type userService interface {
	GetUser(ctx context.Context, id uuid.UUID) (*models.User, error)
}

type flagsService interface {
	GetFlag(ctx context.Context, id string) (*models.Flag, error)
	UpdateDefaultValue(ctx context.Context, id string, defaultValue string) error
}

type notificationService interface {
	Enqueue(ctx context.Context, notification models.Notification, fingerprint string, throttlingSecs float64) error
}

type learningsService interface {
	Create(ctx context.Context, l models.Learning) error
}

type service struct {
	repo                repo
	userService         userService
	flagsService        flagsService
	notificationService notificationService
	learningsService    learningsService
	transactor          transactor
}

func New(
	repo repo,
	userService userService,
	flagsService flagsService,
	notification notificationService,
	learningsService learningsService,
	transactor transactor,
) *service {
	return &service{
		repo:                repo,
		userService:         userService,
		flagsService:        flagsService,
		notificationService: notification,
		learningsService:    learningsService,
		transactor:          transactor,
	}
}
