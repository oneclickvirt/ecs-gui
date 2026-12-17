package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.37"
	UpstreamECSVersion = "v0.2.42"
)

func ReleaseVersion() string {
	return "v" + Version
}
