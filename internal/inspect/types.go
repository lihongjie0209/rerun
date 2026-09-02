package inspect

// Container is a docker inspect object (containers only).
type Container struct {
	ID                      string                  `json:"Id"`
	Name                    string                  `json:"Name"`
	Image                   string                  `json:"Image"`
	AppArmorProfile         string                  `json:"AppArmorProfile"`
	HostConfig              HostConfig              `json:"HostConfig"`
	Config                  Config                  `json:"Config"`
	NetworkSettings         NetworkSettings         `json:"NetworkSettings"`
	Mounts                  []Mount                 `json:"Mounts"`
	Platform                string                  `json:"Platform"`
	ImageManifestDescriptor ImageManifestDescriptor `json:"ImageManifestDescriptor"`
}

// HostConfig holds host-dependent container configuration.
type HostConfig struct {
	Binds                []string                 `json:"Binds"`
	LogConfig            LogConfig                `json:"LogConfig"`
	NetworkMode          string                   `json:"NetworkMode"`
	PortBindings         map[string][]PortBinding `json:"PortBindings"`
	RestartPolicy        RestartPolicy            `json:"RestartPolicy"`
	AutoRemove           bool                     `json:"AutoRemove"`
	VolumeDriver         string                   `json:"VolumeDriver"`
	VolumesFrom          []string                 `json:"VolumesFrom"`
	CapAdd               []string                 `json:"CapAdd"`
	CapDrop              []string                 `json:"CapDrop"`
	CgroupnsMode         string                   `json:"CgroupnsMode"`
	DNS                  []string                 `json:"Dns"`
	DNSOptions           []string                 `json:"DnsOptions"`
	DNSSearch            []string                 `json:"DnsSearch"`
	ExtraHosts           []string                 `json:"ExtraHosts"`
	GroupAdd             []string                 `json:"GroupAdd"`
	IpcMode              string                   `json:"IpcMode"`
	Links                []string                 `json:"Links"`
	OomScoreAdj          int                      `json:"OomScoreAdj"`
	PidMode              string                   `json:"PidMode"`
	Privileged           bool                     `json:"Privileged"`
	PublishAllPorts      bool                     `json:"PublishAllPorts"`
	ReadonlyRootfs       bool                     `json:"ReadonlyRootfs"`
	SecurityOpt          []string                 `json:"SecurityOpt"`
	UTSMode              string                   `json:"UTSMode"`
	UsernsMode           string                   `json:"UsernsMode"`
	ShmSize              int64                    `json:"ShmSize"`
	Runtime              string                   `json:"Runtime"`
	Isolation            string                   `json:"Isolation"`
	CPUShares            int64                    `json:"CpuShares"`
	Memory               int64                    `json:"Memory"`
	NanoCPUs             int64                    `json:"NanoCpus"`
	CgroupParent         string                   `json:"CgroupParent"`
	BlkioWeight          uint16                   `json:"BlkioWeight"`
	BlkioWeightDevice    []WeightDevice           `json:"BlkioWeightDevice"`
	BlkioDeviceReadBps   []ThrottleDevice         `json:"BlkioDeviceReadBps"`
	BlkioDeviceWriteBps  []ThrottleDevice         `json:"BlkioDeviceWriteBps"`
	BlkioDeviceReadIOps  []ThrottleDevice         `json:"BlkioDeviceReadIOps"`
	BlkioDeviceWriteIOps []ThrottleDevice         `json:"BlkioDeviceWriteIOps"`
	CPUPeriod            int64                    `json:"CpuPeriod"`
	CPUQuota             int64                    `json:"CpuQuota"`
	CPURealtimePeriod    int64                    `json:"CpuRealtimePeriod"`
	CPURealtimeRuntime   int64                    `json:"CpuRealtimeRuntime"`
	CpusetCpus           string                   `json:"CpusetCpus"`
	CpusetMems           string                   `json:"CpusetMems"`
	Devices              []DeviceMapping          `json:"Devices"`
	DeviceCgroupRules    []string                 `json:"DeviceCgroupRules"`
	DeviceRequests       []DeviceRequest          `json:"DeviceRequests"`
	MemoryReservation    int64                    `json:"MemoryReservation"`
	MemorySwap           int64                    `json:"MemorySwap"`
	MemorySwappiness     *int64                   `json:"MemorySwappiness"`
	OomKillDisable       *bool                    `json:"OomKillDisable"`
	PidsLimit            *int64                   `json:"PidsLimit"`
	Ulimits              []Ulimit                 `json:"Ulimits"`
	Sysctls              map[string]string        `json:"Sysctls"`
	Tmpfs                map[string]string        `json:"Tmpfs"`
	Mounts               []HostMount              `json:"Mounts"`
	Init                 *bool                    `json:"Init"`
	StorageOpt           map[string]string        `json:"StorageOpt"`
	Annotations          map[string]string        `json:"Annotations"`
	MaskedPaths          []string                 `json:"MaskedPaths"`
	ReadonlyPaths        []string                 `json:"ReadonlyPaths"`
	DetachKeys           string                   `json:"DetachKeys"`
	ContainerIDFile      string                   `json:"ContainerIDFile"`
	ConsoleSize          []int                    `json:"ConsoleSize"`
	CPUCount             int64                    `json:"CpuCount"`
	CPUPercent           int64                    `json:"CpuPercent"`
	IOMaximumBandwidth   uint64                   `json:"IOMaximumBandwidth"`
	IOMaximumIOps        uint64                   `json:"IOMaximumIOps"`
}

// Image is a docker inspect object for an image.
type Image struct {
	ID       string   `json:"Id"`
	RepoTags []string `json:"RepoTags"`
	Config   Config   `json:"Config"`
}

// Config holds portable container configuration.
type Config struct {
	Hostname     string              `json:"Hostname"`
	Domainname   string              `json:"Domainname"`
	User         string              `json:"User"`
	AttachStdin  bool                `json:"AttachStdin"`
	AttachStdout bool                `json:"AttachStdout"`
	AttachStderr bool                `json:"AttachStderr"`
	ExposedPorts map[string]struct{} `json:"ExposedPorts"`
	Tty          bool                `json:"Tty"`
	OpenStdin    bool                `json:"OpenStdin"`
	Env          []string            `json:"Env"`
	Cmd          StringList          `json:"Cmd"`
	Image        string              `json:"Image"`
	WorkingDir   string              `json:"WorkingDir"`
	Entrypoint   StringList          `json:"Entrypoint"`
	Labels       map[string]string   `json:"Labels"`
	StopSignal   string              `json:"StopSignal"`
	StopTimeout  *int                `json:"StopTimeout"`
	Healthcheck  *HealthConfig       `json:"Healthcheck"`
	MacAddress   string              `json:"MacAddress"`
}

// HealthConfig is the container HEALTHCHECK.
type HealthConfig struct {
	Test          []string `json:"Test"`
	Interval      int64    `json:"Interval"`
	Timeout       int64    `json:"Timeout"`
	StartPeriod   int64    `json:"StartPeriod"`
	StartInterval int64    `json:"StartInterval"`
	Retries       int      `json:"Retries"`
}

// NetworkSettings holds runtime network state.
type NetworkSettings struct {
	Networks   map[string]*EndpointSettings `json:"Networks"`
	MacAddress string                       `json:"MacAddress"`
	Ports      map[string][]PortBinding     `json:"Ports"`
}

// ImageManifestDescriptor carries the image platform from inspect.
type ImageManifestDescriptor struct {
	Platform ImagePlatform `json:"platform"`
}

// ImagePlatform is an OCI platform.
type ImagePlatform struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
	Variant      string `json:"variant"`
}

// EndpointSettings is one network attachment.
type EndpointSettings struct {
	IPAMConfig  *EndpointIPAMConfig `json:"IPAMConfig"`
	Aliases     []string            `json:"Aliases"`
	IPAddress   string              `json:"IPAddress"`
	MacAddress  string              `json:"MacAddress"`
	NetworkID   string              `json:"NetworkID"`
	Gateway     string              `json:"Gateway"`
	IPv6Gateway string              `json:"IPv6Gateway"`
}

// EndpointIPAMConfig is a static IP assignment.
type EndpointIPAMConfig struct {
	IPv4Address  string   `json:"IPv4Address"`
	IPv6Address  string   `json:"IPv6Address"`
	LinkLocalIPs []string `json:"LinkLocalIPs"`
}

// PortBinding maps a container port to a host address.
type PortBinding struct {
	HostIP   string `json:"HostIp"`
	HostPort string `json:"HostPort"`
}

// RestartPolicy is the container restart policy.
type RestartPolicy struct {
	Name              string `json:"Name"`
	MaximumRetryCount int    `json:"MaximumRetryCount"`
}

// LogConfig is the logging driver configuration.
type LogConfig struct {
	Type   string            `json:"Type"`
	Config map[string]string `json:"Config"`
}

// HostMount is a requested mount from HostConfig.Mounts (`docker run --mount`).
type HostMount struct {
	Type         string        `json:"Type"`
	Source       string        `json:"Source"`
	Target       string        `json:"Target"`
	ReadOnly     bool          `json:"ReadOnly"`
	TmpfsOptions *TmpfsOptions `json:"TmpfsOptions"`
}

// TmpfsOptions holds tmpfs-specific --mount options.
type TmpfsOptions struct {
	SizeBytes int64  `json:"SizeBytes"`
	Mode      uint32 `json:"Mode"`
}

// Mount is a filesystem mount from inspect.
type Mount struct {
	Type        string `json:"Type"`
	Name        string `json:"Name"`
	Source      string `json:"Source"`
	Destination string `json:"Destination"`
	Driver      string `json:"Driver"`
	Mode        string `json:"Mode"`
	RW          bool   `json:"RW"`
	Propagation string `json:"Propagation"`
}

// DeviceMapping is a host device mapping.
type DeviceMapping struct {
	PathOnHost        string `json:"PathOnHost"`
	PathInContainer   string `json:"PathInContainer"`
	CgroupPermissions string `json:"CgroupPermissions"`
}

// DeviceRequest is a CDI / GPU device request.
type DeviceRequest struct {
	Driver       string            `json:"Driver"`
	Count        int               `json:"Count"`
	DeviceIDs    []string          `json:"DeviceIDs"`
	Capabilities [][]string        `json:"Capabilities"`
	Options      map[string]string `json:"Options"`
}

// WeightDevice is a per-device blkio weight.
type WeightDevice struct {
	Path   string `json:"Path"`
	Weight uint16 `json:"Weight"`
}

// ThrottleDevice is a per-device IO throttle.
type ThrottleDevice struct {
	Path string `json:"Path"`
	Rate uint64 `json:"Rate"`
}

// Ulimit is a POSIX resource limit.
type Ulimit struct {
	Name string `json:"Name"`
	Soft int64  `json:"Soft"`
	Hard int64  `json:"Hard"`
}
