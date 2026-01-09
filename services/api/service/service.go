package service

import (
	"github.com/multimarket-labs/event-services/database"
	"github.com/multimarket-labs/event-services/database/backend"
	"github.com/multimarket-labs/event-services/services/api/models"
	backend2 "github.com/multimarket-labs/event-services/services/api/models/backend"
	"github.com/multimarket-labs/event-services/services/api/validator"
	"github.com/multimarket-labs/event-services/services/common"
)

type Service interface {
	/*
	* ============== authenticator ==============
	 */
	GenerateTOTP(req models.GenerateTOTPRequest) (*models.GenerateTOTPResponse, error)
	VerifyTOTP(req models.VerifyTOTPRequest) (*models.VerifyTOTPResponse, error)

	/*
	* ============== backend user ==============
	 */
	AdminUserLogin(req backend2.AdminLoginRequest) (*backend2.AdminLoginResponse, error)
	AdminLogout(req backend2.AdminLogoutRequest) (*backend2.AdminLogoutResponse, error)

	GetRoleList(req backend2.GetRoleListRequest) (*backend2.GetRoleListResponse, error)
	CreateRole(req backend2.CreateRoleRequest) (*backend2.CreateRoleResponse, error)
	UpdateRole(req backend2.UpdateRoleRequest) (*backend2.UpdateRoleResponse, error)
	DeleteRole(req backend2.DeleteRoleRequest) (*backend2.DeleteRoleResponse, error)
	GetRoleInfo(req backend2.GetRoleInfoRequest) (*backend2.GetRoleInfoResponse, error)
	AdminAuthList(req backend2.AuthListRequest) (*backend2.AuthListResponse, error)
	AdminAuthCreate(req backend2.AuthCreateRequest) (*backend2.AuthCreateResponse, error)
	AdminAuthUpdate(req backend2.AuthUpdateRequest) (*backend2.AuthUpdateResponse, error)
	AdminAuthDelete(req backend2.AuthDeleteRequest) (*backend2.AuthDeleteResponse, error)
}

type HandlerSvc struct {
	v                    *validator.Validator
	db                   *database.DB
	backendAdminDB       backend.AdminDB
	backendAuthDB        backend.AuthDB
	emailService         *common.EmailService
	smsService           *common.SMSService
	authenticatorService *common.AuthenticatorService
	verificationManager  *common.VerificationCodeManager
	siweVerifier         *common.SIWEVerifier
	kodoService          *common.KodoService
	s3Service            *common.S3Service
	jwtSecret            string
}

func New(v *validator.Validator,
	db *database.DB,
	backendUserDB backend.AdminDB,
	emailService *common.EmailService,
	smsService *common.SMSService,
	authenticatorService *common.AuthenticatorService,
	kodoService *common.KodoService,
	s3Service *common.S3Service,
	jwtSecret string,
	domain string,
) Service {
	return &HandlerSvc{
		v:                    v,
		db:                   db,
		backendAdminDB:       backendUserDB,
		backendAuthDB:        db.BackendAuth,
		emailService:         emailService,
		smsService:           smsService,
		authenticatorService: authenticatorService,
		verificationManager:  common.NewVerificationCodeManager(),
		kodoService:          kodoService,
		s3Service:            s3Service,
		siweVerifier:         common.NewSIWEVerifier(jwtSecret, domain),
		jwtSecret:            jwtSecret,
	}
}
