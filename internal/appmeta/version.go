package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.30"
	UpstreamECSVersion = "v0.2.37"
)

func ReleaseVersion() string {
	return "v" + Version
}
