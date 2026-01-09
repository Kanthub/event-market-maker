package service

import (
	"github.com/dapplink-labs/event-market-maker/database"
	"github.com/dapplink-labs/event-market-maker/database/backend"
	"github.com/dapplink-labs/event-market-maker/services/api/models"
	backend2 "github.com/dapplink-labs/event-market-maker/services/api/models/backend"
	"github.com/dapplink-labs/event-market-maker/services/api/validator"
	common2 "github.com/dapplink-labs/event-market-maker/services/common"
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
	emailService         *common2.EmailService
	authenticatorService *common2.AuthenticatorService
	verificationManager  *common2.VerificationCodeManager
	siweVerifier         *common2.SIWEVerifier
	kodoService          *common2.KodoService
	s3Service            *common2.S3Service
	jwtSecret            string
}

func New(v *validator.Validator,
	db *database.DB,
	backendUserDB backend.AdminDB,
	emailService *common2.EmailService,
	authenticatorService *common2.AuthenticatorService,
	kodoService *common2.KodoService,
	s3Service *common2.S3Service,
	jwtSecret string,
	domain string,
) Service {
	return &HandlerSvc{
		v:                    v,
		db:                   db,
		backendAdminDB:       backendUserDB,
		backendAuthDB:        db.BackendAuth,
		emailService:         emailService,
		authenticatorService: authenticatorService,
		verificationManager:  common2.NewVerificationCodeManager(),
		kodoService:          kodoService,
		s3Service:            s3Service,
		siweVerifier:         common2.NewSIWEVerifier(jwtSecret, domain),
		jwtSecret:            jwtSecret,
	}
}
