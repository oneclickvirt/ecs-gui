package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.42"
	UpstreamECSVersion = "v0.2.48"
)

func ReleaseVersion() string {
	return "v" + Version
}
