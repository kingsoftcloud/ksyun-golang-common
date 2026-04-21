package constant

/*
*
app
*/
const (
	AppName = "nomc"       // module name
	DATE    = "2022/10/19" // release date
)

/*
*
ksc http constant
*/
const (
	HEADER_X_TID                    = "X-KSC-REQUEST-TID"
	HEADER_X_KSC_REQUEST_ID         = "X-KSC-REQUEST-ID"
	HEADER_X_KSC_ACCOUNT_ID         = "X-KSC-ACCOUNT-ID"
	HEADER_X_KSC_REGION             = "X-KSC-REGION"
	HEADER_X_KSC_PROFILE            = "X-KSC-PROFILE"
	HEADER_X_KSC_TYPE               = "X-KSC-TYPE"
	HEADER_X_KSC_SOURCE             = "X-KSC-SOURCE"
	HEADER_X_KSC_USER_NAME          = "X-KSC-USER-NAME"
	HEADER_X_KSC_USER_ID            = "X-KSC-USER-ID"
	HEADER_X_KSC_ROLE               = "X-KSC-ROLE"
	HEADERE_X_KSC_USER_EMAIL        = "X-KSC-USER-EMAIL"
	HEADER_X_KSC_SCENE              = "X-KSC-SCENE"
	HEADER_X_KSC_OPERATOR_ID        = "X-KSC-OPERATOR-ID"
	HEADER_X_KSC_USER_TAG           = "X-KSC-USER-TAG"
	HEADER_X_KSC_ASSOCIATED_USER_ID = "X-KSC-ASSOCIATED-USER-ID"
	HEADER_X_KSC_IAM_USER_ID        = "X-KSC-IAM-USER-ID"
)

/*
*
path type
*/
const (
	ONLINE_PAT         = "/online"
	OFFLINE_PATH       = "/offline"
	THIRD_PART_PATH    = "/thirdpart"
	PUBLIC_PART_PATH   = "public"
	INNER_PART_PATH    = "/inner"
	CALLBACK_PART_PATH = "/callback"
)
