package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.24"
	UpstreamECSVersion = "v0.2.31"
)

func ReleaseVersion() string {
	return "v" + Version
}
