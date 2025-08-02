package cmdb_src

type Host struct {
	HostId    int    `json:"hostId" gorm:"column:hostid"`
	HostName  string `json:"hostName" gorm:"column:hostname"`
	HostIp    string `json:"hostIp" gorm:"column:hostip"`
	MacIp     string `json:"macIp" gorm:"column:macip"`
	DeployTag string `json:"deployTag" gorm:"column:deploytag"`
}
type ClusterEnv struct {
	Appname        string `json:"appname"`
	Appcode        string `json:"appcode" gorm:"column:appcode"`
	ID             string `json:"id" gorm:"column:uuid"`
	ServiceOwner   string `json:"serviceOwner" gorm:"column:serviceowner"`
	ProjectManager string `json:"projectManager" gorm:"column:projectmanager"`
	ClusterId      string `json:"clusterId" gorm:"column:clusterid"`
	ClusterName    string `json:"clusterName" gorm:"column:clustername"`
	HostInfo       []Host `json:"hostInfo" gorm:"column:hostInfo"`
}
