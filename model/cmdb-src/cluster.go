package cmdb_src

type Hostdic struct {
	Name       string `json:"name"`
	Ip         string `json:"ip"`
	Appcode    string `json:"appcode"`
	ID         int    `json:"id"`
	ClusterEnv string `json:"cluster_env"`
	DeployTag  string `json:"deploy_tag"`
}
type Hostinfo struct {
	Cluster   int    `json:"cluster"`
	Host      int    `json:"host"`
	Name      string `json:"name"`
	DefaultIp string `json:"default_ip"`
	DeployTag string `json:"deploy_tag"`
}
