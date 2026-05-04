package internal

type CreateDomainResponse struct {
	CNAME   *string `json:"cname,omitempty"`
	Code    *int    `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

// GenericResponse 是 cdnetworks 通用 API 响应结构
type GenericResponse[T any] struct {
	Code    *int    `json:"code,omitempty"`
	Data    *T      `json:"data,omitempty"`
	Message *string `json:"message,omitempty"`
}

type Customer struct {
	Name string `json:"name,omitempty"`
}

type GetZoneListResponseData struct {
	// {"en":"Pagination info", "zh_CN":"分页信息"}
	PageInfo *ResponseDataPageInfo `json:"pageInfo,omitempty" xml:"pageInfo,omitempty" require:"true" type:"Struct"`
	// {"en":"return data", "zh_CN":"返回值"}
	Results []*ZoneData `json:"results,omitempty" xml:"results,omitempty" require:"true" type:"Repeated"`
}

type ResponseDataPageInfo struct {
	// {"en":"total pages", "zh_CN":"总页数"}
	Pages *int `json:"pages,omitempty" xml:"pages,omitempty" require:"true"`
	// {"en":"total count", "zh_CN":"总数量"}
	Count *int `json:"count,omitempty" xml:"count,omitempty" require:"true"`
	// {"en":"num of per page", "zh_CN":"每页数量"}
	PageSize *int `json:"pageSize,omitempty" xml:"pageSize,omitempty" require:"true"`
	// {"en":"current page", "zh_CN":"当前页"}
	Page *int `json:"page,omitempty" xml:"page,omitempty" require:"true"`
}

type ZoneData struct {
	// {"en":"zone id", "zh_CN":"zone的ID"}
	ZoneId *int `json:"zoneId,omitempty" xml:"zoneId,omitempty" require:"true"`
	// {"en":"zone name", "zh_CN":"域名"}
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// {"en":"Serial Number", "zh_CN":"序列号"}
	Serial *int `json:"serial,omitempty" xml:"serial,omitempty" require:"true"`
	// {"en":"TTL", "zh_CN":"TTL"}
	Ttl *int `json:"ttl,omitempty" xml:"ttl,omitempty" require:"true"`
	// {"en":"STATUS CODE ( 0: NEW OR MODIFY ; 1:PENDING TO STAGE; 2: IN STAGE; 3: PENDING TO PRODUCTION;4: IN PRODUCTION; -2: ERROR TO STAGE; -4: ERROR TO PRODUCTION )", "zh_CN":"状态码（0: NEW; 1:PENDING TO STAGE; 2: IN STAGE; 3: PENDING TO PRODUCTION;4: IN PRODUCTION; -2: ERROR TO STAGE; -4: ERROR TO PRODUCTION）"}
	StatusCode *int `json:"statusCode,omitempty" xml:"statusCode,omitempty" require:"true"`
	// {"en":"status code description", "zh_CN":"状态码说明"}
	StatusText *string `json:"statusText,omitempty" xml:"statusText,omitempty" require:"true"`
	// {"en":"Creation time, UTC time(eg: 2012-11-12T02:08:34Z )", "zh_CN":"创建时间，UTC时间(如: 2012-11-12T02:08:34Z )"}
	DateCreated *string `json:"dateCreated,omitempty" xml:"dateCreated,omitempty" require:"true"`
	// {"en":"Modified time, UTC time(eg: 2012-11-12T02:08:34Z )", "zh_CN":"修改时间，UTC时间(如: 2012-11-12T02:08:34Z )"}
	DateModified *string `json:"dateModified,omitempty" xml:"dateModified,omitempty" require:"true"`
	// {"en":"Published time, UTC time(eg: 2012-11-12T02:08:34Z )", "zh_CN":"发布时间，UTC时间(如: 2012-11-12T02:08:34Z )"}
	DatePublished *string `json:"datePublished,omitempty" xml:"datePublished,omitempty" require:"true"`
	// {'en':'product','zh_CN':'产品'}
	Product *string `json:"product,omitempty" xml:"product,omitempty" require:"true"`
	// {"en":"The unicode name of the zone","zh_CN":"zone的unicode名称"}
	Unicode *string `json:"unicode,omitempty" xml:"unicode,omitempty" require:"true"`
	// {'en':'customer info','zh_CN':'客户信息'}
	Customer *Customer `json:"customer,omitempty" xml:"customer,omitempty" require:"true" type:"Struct"`
}

// RecordData 包含所有可能的 DNS 记录类型（按类型分组）
type RecordData struct {
	A     []*BaseRecord `json:"A,omitempty"`
	AAAA  []*BaseRecord `json:"AAAA,omitempty"`
	CNAME []*BaseRecord `json:"CNAME,omitempty"`
	ALIAS []*BaseRecord `json:"ALIAS,omitempty"`
	SOA   []*BaseRecord `json:"SOA,omitempty"`
	MX    []*BaseRecord `json:"MX,omitempty"`
	TXT   []*BaseRecord `json:"TXT,omitempty"`
	NS    []*BaseRecord `json:"NS,omitempty"`
	SRV   []*BaseRecord `json:"SRV,omitempty"`
}

// BaseRecord 是所有记录的公共字段（全指针）
type BaseRecord struct {
	// {"en":"zone id", "zh_CN":"zone的ID"}
	ZoneId *int `json:"zoneId,omitempty" xml:"zoneId,omitempty" require:"true"`
	// {"en":"record id", "zh_CN":"record的ID"}
	RecordId *int `json:"recordId,omitempty" xml:"recordId,omitempty" require:"true"`
	// {"en":"host name", "zh_CN":"域名头"}
	HostName *string `json:"hostName,omitempty" xml:"hostName,omitempty" require:"true"`
	// {"en":"record type", "zh_CN":"record类型值"}
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// {"en":"Get value (RP and SRV do not have this attribute)", "zh_CN":"记录值(RP与SRV没有这个属性)"}
	Value *string `json:"value,omitempty" xml:"value,omitempty" require:"true"`
	// {"en":"ttl", "zh_CN":"ttl"}
	Ttl *int `json:"ttl,omitempty" xml:"ttl,omitempty" require:"true"`
	// {"en":"priority(Only available on SRV type)", "zh_CN":"优先(只有在SRV类型才有)"}
	Priority *int `json:"priority,omitempty" xml:"priority,omitempty" require:"true"`
	// {"en":"weight(Only available on SRV type)", "zh_CN":"权重(只有在SRV类型才有)"}
	Weight *int `json:"weight,omitempty" xml:"weight,omitempty" require:"true"`
	// {"en":"port(Only available on SRV type)", "zh_CN":"端口(只有在SRV类型才有)"}
	Port *int `json:"port,omitempty" xml:"port,omitempty" require:"true"`
	// {"en":"target domain(Only available on SRV type)", "zh_CN":"目标域名(只有在SRV类型才有)"}
	Target *string `json:"target,omitempty" xml:"target,omitempty" require:"true"`
	// {"en":"mail box name(Only available on RP type)", "zh_CN":"电子邮件域名(只有在RP类型才有)"}
	MailboxName *string `json:"mailboxName,omitempty" xml:"mailboxName,omitempty" require:"true"`
	// {"en":"domain name(Only available on RP type)", "zh_CN":"域名(只有在RP类型才有)"}
	DomainName *string `json:"domainName,omitempty" xml:"domainName,omitempty" require:"true"`
	// {"en":"preference(Only available on MX type)", "zh_CN":"优先级(只有在MX类型才有)"}
	Preference *int `json:"preference,omitempty" xml:"preference,omitempty" require:"true"`
	// {'en':'Unicode name of hostName','zh_CN':'域名头的unicode名称'}
	HostUnicode *string `json:"hostUnicode,omitempty" xml:"hostUnicode,omitempty" require:"true"`
}

type CreateRecordRequest struct {
	// {"en":"host name", "zh_CN":"域名头"}
	HostName *string `json:"hostName,omitempty" xml:"hostName,omitempty" require:"true"`
	// {"en":"(SOA,A,AAAA,CNAME,TXT,SRV,MX,ALIAS,RP,SPF,PTR,NS)", "zh_CN":"record类型值（SOA,A,AAAA,CNAME,TXT,SRV,MX,ALIAS,RP,SPF,PTR,NS）"}
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// {"en":"Get value (SRV value: '${priority} ${weight} ${port} ${target}'; RP value: '${mailboxName} ${domainName}' )", "zh_CN":"记录值(SRV值为：'${priority} ${weight} ${port} ${target}'; RP值为：'${mailboxName} ${domainName}')"}
	Value *string `json:"value,omitempty" xml:"value,omitempty" require:"true"`
	// {"en":"ttl", "zh_CN":"ttl"}
	Ttl *int `json:"ttl,omitempty" xml:"ttl,omitempty" require:"true"`
	// {"en":"MX preference (Only available on MX type, default is 10)", "zh_CN":"MX类型的优先级(只有在MX类型才有, 默认为10)"}
	Data *int `json:"data,omitempty" xml:"data,omitempty" require:"true"`
}

// DomainInfo 表示 CDN 域名配置信息
type DomainInfo struct {
	// {"en":"The deployment status of the accelerate domain name. Deployed indicates that the accelerated domain name configuration is complete. InProgress indicates that the deployment task of the accelerated domain name configuration is still in progress, and may be in queue, deployed, or failed.", "zh_CN":"加速域名的部署状态。部署表示加速域名配置已完成。InProgress表示加速域名配置的部署任务仍在进行中，可能正在排队、部署或失败。"}
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// {"en":"Ssl certificate settings, used to set the ssl certificate configuration for the accelerated domain name", "zh_CN":"Ssl证书设置，用于设置加速域名的Ssl证书配置"}
	Ssl *QueryCdnDomainServiceResponseSsl `json:"ssl,omitempty" xml:"ssl,omitempty" require:"true" type:"Struct"`
	// {"en":"Accelerated domain name service types, including the following: 1028 : Content Acceleration; 1115 : Dynamic Web Acceleration; 1369 : Media Acceleration - RTMP 1391 : Download Acceleration 1348 : Media Acceleration Live Broadcast 1551 : Flood Shield", "zh_CN":"加速的域名服务类型，包括： 1028：内容加速； 1115：动态Web加速； 1369：媒体加速； 1391：下载加速； 1348：媒体加速直播 1551 : Flood Shield"}
	ServiceType *string `json:"service-type,omitempty" xml:"service-type,omitempty" require:"true"`
	// {"en":"back-to-origin policy setting, used to set the source station information and back-to-origin policy of the accelerated domain name", "zh_CN":"回源策略设置，用于设置加速域名的源站信息和回源策略"}
	OriginConfig *QueryCdnDomainServiceResponseOriginConfig `json:"origin-config,omitempty" xml:"origin-config,omitempty" require:"true" type:"Struct"`
	// {"en":"Speed up the activation of the domain name. This is false when the accelerated domain name service is disabled; true when the accelerated domain name service is enabled.", "zh_CN":"加快域名的状态。 如果禁用了加速域名服务，则为false；否则为true。"}
	Enabled *string `json:"enabled,omitempty" xml:"enabled,omitempty" require:"true"`
	// {"en":"Accelerated domain name", "zh_CN":"加速域名名称"}
	DomainName *string `json:"domain-name,omitempty" xml:"domain-name,omitempty" require:"true"`
	// {"en":"Accelerated domain CertificateID returned by the system", "zh_CN":"系统返回的加速域名ID"}
	DomainId *string `json:"domain-id,omitempty" xml:"domain-id,omitempty" require:"true"`
	// {"en":"Remarks, up to 1000 characters", "zh_CN":"备注，最多1000个字符"}
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty" require:"true"`
	// {"en":"Accelerate the CDN service status of the domain name, true means to enable the CDN acceleration service; false means to cancel the CDN acceleration service.", "zh_CN":"加速域名的CDN服务状态，true表示启用CDN加速服务； false表示取消CDN加速服务。"}
	CdnServiceStatus *string `json:"cdn-service-status,omitempty" xml:"cdn-service-status,omitempty" require:"true"`
	// {"en":"It is cache policy settings for setting cache rules of accelerated domain names Note: The default is that the higher ranked rules have higher priority.", "zh_CN":"它是用于设置加速域名的缓存规则的缓存策略设置 注意：默认情况是排名较高的规则具有更高的优先级。"}
	CacheBehavior []*QueryCdnDomainServiceResponseCacheBehavior `json:"cache-behavior,omitempty" xml:"cache-behavior,omitempty" require:"true" type:"Repeated"`
	// {"en":"Pass the response header of client IP.", "zh_CN":"传递客户端IP的响应头。"}
	HeaderOfClientip *string `json:"header-of-clientip,omitempty" xml:"header-of-clientip,omitempty" require:"true"`
	// {"en":"The live push-pull stream type, the optional values are pull and push, pull means pull flow; push means push flow.", "zh_CN":"直播推拉流类型，可选值为pull和push，pull表示拉流；   push表示推流。"}
	DomainStreamType *string `json:"domain-stream-type,omitempty" xml:"domain-stream-type,omitempty" require:"true"`
	// {"en":"contract-id", "zh_CN":"合同号"}
	ContractId *string `json:"contract-id,omitempty" xml:"contract-id,omitempty" require:"true"`
	// {"en":"item-id", "zh_CN":"产品号"}
	ItemId *string `json:"item-id,omitempty" xml:"item-id,omitempty" require:"true"`
	// {"en":"CNAME of accelerate domain,for example:7nt6mrh7sdkslj.cdn30.com", "zh_CN":"加速域名对应的CNAME域名，例如：7nt6mrh7sdkslj.cdn30.com"}
	Cname *string `json:"cname,omitempty" xml:"cname,omitempty" require:"true"`
	// {"en":"The WAF protection status, true or false.", "zh_CN":"是否开始WAF防护"}
	WafEnable *string `json:"waf-enable,omitempty" xml:"waf-enable,omitempty" require:"true"`
	// {"en":"Cache file HOST (use required).", "zh_CN":"缓存文件HOST（使用需申请） 缓存HOST域名和加速域名的”缓存规则”必须一致 注意：该节点下的相关参数配置，除开通API调用权限外，还需要联系专属客服申请开通对应的API客户模板"}
	CacheHost         *string             `json:"cache-host,omitempty" xml:"cache-host,omitempty" require:"true"`
	VisitControlRules *[]VisitControlRule `json:"visit-control-rules,omitempty" xml:"visit-control-rules,omitempty" require:"true" type:"Struct"`
	CreatedDate       *string             `json:"created-date,omitempty" xml:"created-date,omitempty" require:"true"`
	LastModified      *string             `json:"last-modified,omitempty" xml:"last-modified,omitempty" require:"true"`
	Code              *string             `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	Message           *string             `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}

type VisitControlRule struct {
	PathPattern      *string   `json:"path-pattern,omitempty"`
	AllowNullReferer *string   `json:"allownullreferer,omitempty"`
	ValidReferers    *Referers `json:"valid-referers,omitempty"`
	InvalidReferers  *Referers `json:"invalid-referers,omitempty"`
	ForbiddenIPs     *string   `json:"forbidden-ips,omitempty"`
	AllowedIPs       *string   `json:"allowed-ips,omitempty"`
	ForbiddenUAs     *string   `json:"forbidden-uas,omitempty"`
	AllowedUAs       *string   `json:"allowed-uas,omitempty"`
}

type Referers struct {
	Referer []string `json:"referer"`
}

type QueryCdnDomainServiceResponseCacheBehavior struct {
	// {"en":"The url matching mode supports fuzzy regularization. The optional values are: /(a|b)/*.(jpg|bmp|png|gif) and other regular contents. The fuzzy regularization description is as follows: /*: Match all files /*.jpg: All jpg files also contain all jpg files in subdirectories such as /xx/. /*.(jpg|gif): All jpg or gif files, including all jpg or gif files in subdirectories such as /xx/. /a/*: All files in directory a, including all files in subdirectories such as /a/xx/. /(a|b)/*.jpg: All jpg files in directory a or directory b also contain all jpg files under /(a/b)/xx/.", "zh_CN":"网址匹配模式支持模糊正则化。 可选值是：/(a|b)/*.(jpg|bmp|png|gif）和其他常规内容。 模糊正则化描述如下： / *：匹配所有文件 /*.jpg：所有jpg文件还包含子目录（例如/ xx /）中的所有jpg文件。 /*.(jpg|gif）：所有jpg或gif文件，包括/ xx /等子目录中的所有jpg或gif文件。 / a / *：目录a中的所有文件，包括/ a / xx /等子目录中的所有文件。 /(a|b)/*.jpg：目录a或目录b中的所有jpg文件也包含/（a / b）/ xx /下的所有jpg文件。"}
	PathPattern *string `json:"path-pattern,omitempty" xml:"path-pattern,omitempty" require:"true"`
	// {"en":"Cache time, and its unit is in seconds. There is no upper limit on the cache time rule. This time is set attuned to the customer is own needs. If the customer feels that some of the files do not change frequently, then the setting is longer. For example, the text class js, css, html, etc. can be set shorter, the picture, video and audio classes can be set longer (because file will be replaced by the new file due to the file heat algorithm, the suggestion that the length should not exceed one month)", "zh_CN":"缓存时间，单位为秒。 缓存时间规则没有上限。 此时间设置为适合客户自己的需求。 如果客户认为某些文件不经常更改，则设置会更长。 例如，可以将文本类js，css，html等设置为较短，将图片，视频和音频类设置为较长（由于文件加热算法，文件将被新文件替换，因此建议 长度不得超过一个月）"}
	CacheTtl *string `json:"cache-ttl,omitempty" xml:"cache-ttl,omitempty" require:"true"`
	// {"en":"Ignore that the source station does not cache the header. The optional values are true and false, which are used to ignore the two configurations of cache-control in the request header (private, no-cache) and the authorization set by the client. The true indicates that the source station is settings for the three are ignored. Enables resources to be cached on the service node in the form of cache-control: public, and then our nodes can cache this type of resource and provide acceleration services. False means that when the source station sets cache-control: private, cache-control: no-cache for a resource or specifies to cache according to authorization, our service node will not cache such files.", "zh_CN":"忽略源站不缓存头。 可选值true和false，用于忽略请求标头中的缓存控制的两种配置（专用，无缓存）和客户端设置的授权。 true表示忽略源站的三个设置。 使资源能够以cache-control：public的形式缓存在服务节点上，然后我们的节点可以缓存这种类型的资源并提供加速服务。 False表示当源站点为资源设置缓存控制：私有，缓存控制：无缓存或指定根据授权进行缓存时，我们的服务节点将不会缓存此类文件。"}
	IgnoreCacheControl *string `json:"ignore-cache-control,omitempty" xml:"ignore-cache-control,omitempty" require:"true"`
}

type QueryCdnDomainServiceResponseSsl struct {
	// {"en":"Use a certificate, the optional values are true and false, true means using the certificate, false means not using the certificate", "zh_CN":"使用证书，可选值为true和false，true表示使用证书，false表示不使用证书"}
	UseSsl *string `json:"use-ssl,omitempty" xml:"use-ssl,omitempty" require:"true"`
	// {"en":"Use sni certificate, the optional values are true and false, true means use sni certificate, false means use non-sni certificate", "zh_CN":"使用sni证书，可选值为true和false，true表示使用sni证书，false表示使用非sni证书"}
	UseForSni *string `json:"use-for-sni,omitempty" xml:"use-for-sni,omitempty" require:"true"`
	// {"en":"Certificate CertificateID. The certificate CertificateID returned by the system after the new certificate is successfully added.", "zh_CN":"证书ID。成功添加新证书后系统返回的证书ID。"}
	SslCertificateId *string `json:"ssl-certificate-id,omitempty" xml:"ssl-certificate-id,omitempty" require:"true"`
}

type QueryCdnDomainServiceResponseOriginConfig struct {
	// {"en":"Return source address, which can be IP or domain name.", "zh_CN":"回源地址，可以是IP或域名。"}
	OriginIps *string `json:"origin-ips,omitempty" xml:"origin-ips,omitempty" require:"true"`
	// {"en":"Back-to-origin HOST is used to change the HOST field in the source HTTP request header.", "zh_CN":"Back-to-origin HOST用于更改源HTTP请求标头中的HOST字段。"}
	DefaultOriginHostHeader *string `json:"default-origin-host-header,omitempty" xml:"default-origin-host-header,omitempty" require:"true"`
	OriginPort              string  `json:"origin-port,omitempty" xml:"origin-port,omitempty" require:"true" type:"Repeated"`
}

type QueryCdnDomainServiceResponseOriginConfigAdvOriginConfigAdvOriginConfig struct {
	// {"en":"The advanced source mainly returns the source IP. Multiple IPs are separated by a semicolon \";\", and the return source IP cannot be repeated.", "zh_CN":"高级源返回源IP。 多个IP以分号“;”分隔，并且返回源IP无法重复。"}
	MasterIps *string `json:"master-ips,omitempty" xml:"master-ips,omitempty" require:"true"`
	// {"en":"Advanced source backup source IP, multiple IPs are separated by semicolon \";\", and the return source IP cannot be duplicated.", "zh_CN":"高级源备份源IP，多个IP用分号“;”分隔，并且返回源IP无法重复。"}
	BackupIps *string `json:"backup-ips,omitempty" xml:"backup-ips,omitempty" require:"true"`
}

type AddCdnDomainRequest struct {
	// {"en":"The current version is 1.0.0","zh_CN":"版本号，当前版本号1.0.0"}
	Version *string `json:"version,omitempty" xml:"version,omitempty" require:"true"`
	// {"en":"CDN accelerated domain name. Support generic domain name, witch starts with a dot, such as: .example.com, If the domain example.com have China ICP, then the domain name xx.example.com have ICP too.","zh_CN":"需要接入CDN的域名。支持泛域名，以符号“.”开头，如：.example.com，\n泛域名也包含多级 a.b.example.com。 如果example.com已备案，那么域名xx.example.com则不需要备案。"}
	DomainName  *string `json:"domain-name,omitempty" xml:"domain-name,omitempty" require:"true"`
	ServiceType *string `json:"service-type,omitempty" xml:"service-type,omitempty" require:"true"`
	// {"en":"The value should be an effective domain. The added domain will copy the config of this domain.","zh_CN":"指定参考域名。当使用参考域名来新增域名是，新域名将复用参考域名的配置"}
	ReferencedDomainName *string `json:"referenced-domain-name,omitempty" xml:"referenced-domain-name,omitempty"`
	// {"en":"Configure single template. If you want to add a new accelerated domain name with a specified configuration, you can use a specified configured template. For details, please consult the corresponding customer support staff.","zh_CN":"配置单模板，特定的使用场景下，如果希望新增的加速域名参照某些指定配置时，可以指定配置单模板，具体使用请咨询对应的客户负责人。"}
	ConfigFormId *string `json:"config-form-id,omitempty" xml:"config-form-id,omitempty"`
	// {"en":"The optional value is: true or false.","zh_CN":"是否纯海外加速，入参范围：true、false"}
	AccelerateNoChina *string `json:"accelerate-no-china,omitempty" xml:"accelerate-no-china,omitempty"`
	// {"en":"The id of contract, such as 40015677","zh_CN":"合同号，如40015677"}
	ContractId *string `json:"contract-id,omitempty" xml:"contract-id,omitempty" require:"true"`
	// {"en":"The id of product, such as 10","zh_CN":"产品号，如10"}
	ItemId *string `json:"item-id,omitempty" xml:"item-id,omitempty" require:"true"`
	// {"en":"An alias for public service cname. When you have multiple domains that need to share a cname, then you may specify a cname-label here. If domains use the same cname-label, they will share the same cname and has the same dns coverage. Note: 1. Restrictions on domains with the same cname-label: they should have the same acceleration type,  certificate (if use ssl), service areas. 2. Multiple internal domains can share the same cname; multiple sni https domains can share the same cname as wll. 3. When a single domain uses a cname-label, it can be cancelled acceleration; while multiple domains are not allowed to cancel acceleration for part of them.","zh_CN":"共用一级别名，客户存在较多一级域名共用的需求，因此在接口中引入cname-label标识，即拥有相同cname-label的一组域名，共用一级cname。当加速域名的加速区域、加速类型、资源链是一致的时候，建议使用共用一级别名，相同的业务使用相同一级别名cname。 注意： 1、拥有相同cname-label的域名共用一级cname，且有完全一致的dns覆盖 2、共用一级的约束：配置一致、加速类型一致、证书id一致（如果有证书）、加速区域一致、平台套餐一致 3、多个http域名可共用一级，多个sni https域名可共用一级，多个共享证书域名可共用一级 4、单个域名使用cname-label时，域名可取消加速；多个域名共用一级时，不允许取消加速这些域名 5、支持通过修改cname-label达到修改cname的目的"}
	CnameLabel *string `json:"cname-label,omitempty" xml:"cname-label,omitempty"`
	// {"en":"Remarks, up to 1000 characters","zh_CN":"备注信息，最大限制1000个字符"}
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// {"en":"Pass the response header of client IP. The optional values are Cdn-Src-Ip, X-Forwarded-For and ori_X-Forwarded-For. The default value is Cdn-Src-Ip.","zh_CN":"传递客户端ip的响应头部，可选值为Cdn-Src-Ip、X-Forwarded-For、ori_X-Forwarded-For\n1） Cdn-Src-Ip： 回源头部名称为Cdn-Src-Ip，获取与节点进行建联的IP作为客户端IP传递回源。\n2） X-Forwarded-For： 回源头部名称为X-Forwarded-For，携带的客户端IP值是Cdn-Src-Ip获取到的建联IP。\n3） ori_X-Forwarded-For：客户端请求CDN节点时会自带X-Forwarded-For，则CDN透传此头部和值回源。"}
	HeaderOfClientip *string `json:"header-of-clientip,omitempty" xml:"header-of-clientip,omitempty"`
	// {"en":"Back-to-origin policy setting, which is used to set the origin site information and the back-to-origin policy of the accelerated domain name","zh_CN":"回源策略设置，用于设置加速域名的源站信息和回源策略"}
	OriginConfig *AddCdnDomainRequestOriginConfig `json:"origin-config,omitempty" xml:"origin-config,omitempty" require:"true" type:"Struct"`
	// {"en":"Live domain configuration, used to set the livestream acceleration domain origin config.\nNote: In addition to the API call permission, you need to contact the dedicated customer service to apply for the corresponding API client template.","zh_CN":"直播域名配置，用于设置直播加速域名的推拉流（使用需申请）\n注意：该节点下的相关参数配置，除开通API调用权限外，还需要联系专属客服申请开通对应的API客户模板"}
	LiveConfig *AddCdnDomainRequestLiveConfig `json:"live-config,omitempty" xml:"live-config,omitempty" type:"Struct"`
	// {"en":"Livestream domain settings. Set the publishing point of the live push-pull domain.\nnote:\n1. The pull stream and the corresponding push stream domain must be configured with the same publishing point.\n2. If you are not going to modify the publishing point, please do not pass this param.\n3. The publishing point adopts the overlay update. Each time you modify, you need to submit all the publishing points. You cannot submit only the parts that need to be modified.","zh_CN":"设置直播推拉流域名的发布点\n注意：\n1、拉流和对应的推流域名，必须配置相同的发布点；\n2、不想修改发布点时，不要传入该节点及以下入参；\n3、发布点采用覆盖式更新，每次修改时，需要提交全部发布点，不能仅提交需要修改的部分。"}
	PublishPoints []*AddCdnDomainRequestPublishPoints `json:"publish-points,omitempty" xml:"publish-points,omitempty" type:"Repeated"`
	// {"en":"SSL settings, to bind a certificate with the accelerated domain. You can use the sdk [AddCertificate] to upload your  certificates. If you want to modify a certificate, please use the sdk: [UpdateCertificate]","zh_CN":"ssl证书设置，用于设置加速域名的ssl证书配置。上传证书请使用接口：【新增证书V2】；若要修改证书，请使用接口：【修改证书V2】"}
	Ssl *AddCdnDomainRequestSsl `json:"ssl,omitempty" xml:"ssl,omitempty" type:"Struct"`
	// {"en":"Auto add certificate when value is 1.","zh_CN":"自动创建证书，1-是"}
	AutoAddCertificate *string `json:"auto-add-certificate,omitempty" xml:"auto-add-certificate,omitempty"`
	// {"en":"Control group name, specifies which control group the domain will be added to.","zh_CN":"服务组名称，用来指定域名添加后在哪个服务组中"}
	ControlGroupName *string `json:"control-group-name,omitempty" xml:"control-group-name,omitempty"`
	// {"en":"Status ID Caching Rule Configuration, parent node\n1. When you need to set status code caching rules, this must be filled in.","zh_CN":"状态码缓存规则配置，父标签\n1.需要设置状态码缓存规则时，此项必填"}
	HttpCodeCacheRules []*AddCdnDomainRequestHttpCodeCacheRules `json:"internal-code-cache-rules,omitempty" xml:"internal-code-cache-rules,omitempty" type:"Repeated"`
	// {"en":"Open or close websocket function, parent node, you can set <websocketSwitch/> to clear this configuration.\nScope of application: wsa, web pages","zh_CN":"开启或关闭websocket功能，父标签，为<websocketSwitch/>则清空websocket开关配置\n适用范围：wsa、网页"}
	WebsocketSwitch *AddCdnDomainRequestWebsocketSwitch `json:"websocket-switch,omitempty" xml:"websocket-switch,omitempty" type:"Struct"`
	// {"en":"redirection function\nnote:\n1. Define a set of internal redirected content. If there is internal redirected content, this field is required.","zh_CN":"一级服务改写替换&mdash;二级服务 内部重定向\n注意：\n1. 定义一组内部重定向内容，，如果有使用内部重定向内容，此项必填\n2. 如果有开启其他高级配置（如防盗链配置），有些配置可能会有配置冲突，建议先与技术支持人员确认"}
	RewriteRuleSettings []*AddCdnDomainRequestRewriteRuleSettings `json:"rewrite-rule-settings,omitempty" xml:"rewrite-rule-settings,omitempty" type:"Repeated"`
	// {"en":"Http2.0 settings, used to enable or disable http2.0, parent node.","zh_CN":"http2.0设置，用于设置http2.0的开启或关闭，父标签"}
	Http2Setting *AddCdnDomainRequestHttp2Setting `json:"http2-setting,omitempty" xml:"http2-setting,omitempty" type:"Struct"`
	// {"en":"Back to origin rewrite rule.","zh_CN":"修改回源协议和端口；若要按原始请求回源，则可清空该对象，示例\"backToOriginRewriteRule\":{}"}
	BackToOriginRewriteRule *AddCdnDomainRequestBackToOriginRewriteRule `json:"back-to-origin-rewrite-rule,omitempty" xml:"back-to-origin-rewrite-rule,omitempty" type:"Struct"`
	// {"en":"Http header settings\nnote:\n1. indicating that you need to set the internal header, this field is required","zh_CN":"http头设置\n注意：\n1. 表示需要设置http头，此项必填"}
	HeaderModifyRules []*AddCdnDomainRequestHeaderModifyRules `json:"header-modify-rules,omitempty" xml:"header-modify-rules,omitempty" type:"Repeated"`
	// {"en":"Cache time configuration\nnote:\n1. When you need to cancel the cache time configuration setting, you can pass in the empty node <cache-time-behaviors></cache-time-behaviors>.\n2. When it is required to set the cache time configuration, this item is required.","zh_CN":"缓存时间配置\n注意：\n1. 需要取消缓存时间配置设置时，可以传入空节点<cache-time-behaviors></cache-time-behaviors>。\n2. 表示需要设置缓存时间配置时，此项必填"}
	CacheBehaviors []*AddCdnDomainRequestCacheBehaviors `json:"cache-behaviors,omitempty" xml:"cache-behaviors,omitempty" type:"Repeated"`
	// {"en":"Return path rewrite configuration\n\n1. When you need to set the rewrite configuration of the backsource path, this must be filled in","zh_CN":"回源路径改写配置\n1.需要设置回源路径改写配置时，此项必填"}
	OriginRulesRewrites []*AddCdnDomainRequestOriginRulesRewrites `json:"origin-rules-rewrites,omitempty" xml:"origin-rules-rewrites,omitempty" type:"Repeated"`
	// {"en":"Change servers configuration, parent tag\n1. This must be filled when the hotlinking configuration of streaming media needs to be set","zh_CN":"【接入域名跳转】\n注意：\n1、表示需要设置【接入域名跳转】，此项必填"}
	ChangeServers []*AddCdnDomainRequestChangeServers `json:"change-servers,omitempty" xml:"change-servers,omitempty" type:"Repeated"`
	// {"en":"resource group id","zh_CN":"资源ID"}
	ResourceGroupId *string `json:"resource-group-id,omitempty" xml:"resource-group-id,omitempty"`
	// 安全策略
	VisitControlRules *[]VisitControlRule `json:"visit-control-rules,omitempty" xml:"visit-control-rules,omitempty" require:"true" type:"Struct"`
}

type AddCdnDomainResponse struct {
	// {"en":"httpstatus=202; Indicates that the new domain API was successfully invoked, and the current deployment of the new domain can be viewed using x-cnc-request-id in the header","zh_CN":"httpstatus=202;   表示成功调用新增域名接口，可使用header中的x-cnc-request-id查看当前新增域名的部署情况"}
	HttpStatus *int `json:"httpStatus,omitempty" xml:"httpStatus,omitempty" require:"true"`
	// {"en":"Uniquely identified id for querying tasks per request (for all API)","zh_CN":"唯一标示的id，用于查询每次请求的任务 （适用全部接口）"}
	XCncRequestId *string `json:"x-cnc-request-id,omitempty" xml:"x-cnc-request-id,omitempty" require:"true"`
	// {"en":"The URL used to access the domain information, where domain-id is the unique token generated by our cloud platform for the domain name and whose value is a string.","zh_CN":"响应信用于访问该域名信息的URL，其中domain-id为我司云平台为该域名生成的唯一标示，其值为字符串。"}
	Location *string `json:"location,omitempty" xml:"location,omitempty" require:"true"`
	// {"en":"The name of the service domain automatically generated by the My company, for example: xxxx.cdn30.com","zh_CN":"由我司自动生成的服务域名名称，例如：xxxx.cdn30.com"}
	Cname *string `json:"cname,omitempty" xml:"cname,omitempty" require:"true"`
	// {"en":"Request result code","zh_CN":"请求结果状态码"}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"Response information, when success is successful","zh_CN":"响应信息，成功时为success"}
	Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}

type AddCdnDomainRequestOriginConfig struct {
	// {"en":"Origin site address, which can be an IP or a domain name.\n1. IP is separated by semicolons and multiple IPs are supported.\n2. Only one domain name can be entered. IP and domain names cannot be entered at the same time.\n3. Maximum character limit is 500.","zh_CN":"回源地址，可以是IP或域名。 1. IP以分号分隔，支持多个。 2. 域名只能输入一个。IP与域名不能同时输入。 3.限制最大不能超过500个字符长度。"}
	OriginIps *string `json:"origin-ips,omitempty" xml:"origin-ips,omitempty"`
	// {"en":"The Origin HOST for changing the HOST field in the return source HTTP request header.\nNote: It should be domain or IP format. For domain name format, each segement separated by a dot, does not exceed 62 characters, the total length should not exceed 128 characters.","zh_CN":"回源HOST，用于更改回源HTTP请求头中的HOST字段。支持格式为: 域名或ip。\n注意：必须符合ip/域名格式规范。如果是域名，则域名每段（点号分隔）长度小于等于62，域名总长度小于等于128。"}
	DefaultOriginHostHeader *string `json:"default-origin-host-header,omitempty" xml:"default-origin-host-header,omitempty"`
	// {"en":"Origin port, Value cannot be zero","zh_CN":"回源请求端口，不能为0"}
	OriginPort *string `json:"origin-port,omitempty" xml:"origin-port,omitempty"`
}
type AddCdnDomainRequestLiveConfig struct {
	// {"en":"The live push-pull stream type, the optional values are pull and push, pull means pull flow; push means push flow.","zh_CN":"直播推拉流类型，可选值为pull和push，pull表示拉流；   push表示推流。"}
	StreamType *string `json:"stream-type,omitempty" xml:"stream-type,omitempty"`
	// {"en":"The push-pull domain name is used to set the push-flow domain name corresponding to the live streaming domain name. When the stream-type is pull, at least one of the source IP address and the corresponding push-stream domain name is not empty. When the stream-type is push, Incoming.","zh_CN":"配套推流域名，用于设置直播拉流域名对应的推流域名，当stream-type为pull时，源站IP和配套推流域名至少一个不为空；当stream-type为push时，无需传入。"}
	OriginPushHost *string `json:"origin-push-host,omitempty" xml:"origin-push-host,omitempty"`
	// {"en":"Source station IP. When the stream-type is pull, at least one of the source station IP and the companion push stream domain name is not empty.\n1. If it is a push-pull flow package, fill in 127.0.0.1, and the system will also default to 127.0.0.1.\n2. If it is directly returning to the source, fill in the source IP of the source pull stream.","zh_CN":"源站IP，当stream-type为pull时，源站IP和配套推流域名至少一个不为空。\n1、如果是推拉流配套，则填写127.0.0.1，不传系统也默认为127.0.0.1\n2、如果是直接回源拉流，则填写回源拉流的源站IP"}
	OriginIps *string `json:"origin-ips,omitempty" xml:"origin-ips,omitempty"`
}
type AddCdnDomainRequestPublishPoints struct {
	// {"en":"Publish point, support multiple, multiple values separated by ||,do not pass the system by default to generate a publishing point uri for slash /","zh_CN":"发布点，支持多个，多个值用||隔开，不传系统默认生成一条发布点uri为“/”"}
	Uri *string `json:"uri,omitempty" xml:"uri,omitempty"`
}
type AddCdnDomainRequestSsl struct {
	// {"en":"Use a certificate, the optional values are true and false, true means to use the certificate, false means not to use the certificate","zh_CN":"使用证书，可选值为true和false，true表示使用证书，false表示不使用证书"}
	UseSsl *string `json:"use-ssl,omitempty" xml:"use-ssl,omitempty"`
	// {"en":"Use sni certificate, the optional values are true and false, true means use sni certificate, false means use shared certificate (not supported)","zh_CN":"使用sni证书，可选值为true和false，true表示使用sni证书，false表示使用合用证书（暂不支持）"}
	UseForSni *string `json:"use-for-sni,omitempty" xml:"use-for-sni,omitempty"`
	// {"en":"Use sni certificate, the optional values are true and false, true means use sni certificate, false means use shared certificate (not supported)","zh_CN":"证书ID，新增证书成功后，系统返回的证书ID，use-ssl为true时，才能传ssl-certificate-id。"}
	SslCertificateId *string `json:"ssl-certificate-id,omitempty" xml:"ssl-certificate-id,omitempty"`
}
type AddCdnDomainRequestHttpCodeCacheRules struct {
	// {"en":"Configure HTTP status code, parent node","zh_CN":"配置http状态码，父标签"}
	HttpCodes []*string `json:"internal-codes,omitempty" xml:"internal-codes,omitempty" type:"Repeated"`
	// {"en":"Define the caching time of the specified status code in units s, 0 to indicate no caching","zh_CN":"配置指定的状态码的缓存时间，单位s，0表示不缓存"}
	CacheTtl *string `json:"cache-ttl,omitempty" xml:"cache-ttl,omitempty"`
}
type AddCdnDomainRequestWebsocketSwitch struct {
	// {"en":"Whether to turn on the websocket function, the allowable values are true and false, default false","zh_CN":"是否开启websocket功能,允许值为true和false，默认为否"}
	IsOpenWebsocket *string `json:"is-open-websocket,omitempty" xml:"is-open-websocket,omitempty"`
}
type AddCdnDomainRequestRewriteRuleSettings struct {
	// {"en":"Configuration item: new url\nIndicates the protocol method after rewriting, such as: http://$1","zh_CN":"配置项：新url\n表示改写后的协议方式，如：http://$1\n如果请求重定向带状态码则参考入参：301:https://$1\n注：如果url含域名，则域名需要是本身。"}
	AfterValue *string `json:"after-value,omitempty" xml:"after-value,omitempty"`
	// {"en":"gif png bmp jpeg jpg html htm shtml mp3 wma flv mp4 wmv zip exe rar css txt ico js swf m3u8 xml f4m bootstarp ts","zh_CN":"匹配条件：文件类型，多个请以英文;分隔，可选值：gif png bmp jpeg jpg html htm shtml mp3 wma flv mp4 wmv zip exe rar css txt ico js swf m3u8 xml f4m bootstarp ts"}
	FileType *string `json:"file-type,omitempty" xml:"file-type,omitempty"`
	// {"en":"Matching condition: Custom file type, please separate them by semicolon.","zh_CN":"匹配条件：自定义文件类型，多个请以英文;分隔。"}
	CustomFileType *string `json:"custom-file-type,omitempty" xml:"custom-file-type,omitempty"`
	// {"en":"Region","zh_CN":"用户区域"}
	OperatorsArea *string `json:"operators-area,omitempty" xml:"operators-area,omitempty"`
	// {"en":"Ignore case, the optional value is true or false, true means to ignore case; false means not to ignore case;\nWhen adding a new configuration item, the default is not true.\nIf the client passes a null value: such as <ignore-letter-case></ignore-letter-case>, the configuration is cleared.","zh_CN":"忽略大小写，可选值为true或false，true表示忽略大小写；false表示不忽略大小写；\n新增配置项时，不传默认为 true\n如果客户传了空值：如<ignore-letter-case></ignore-letter-case>，则表示清空配置"}
	IgnoreLetterCase *string `json:"ignore-letter-case,omitempty" xml:"ignore-letter-case,omitempty"`
	// {"en":"Exceptional region","zh_CN":"例外的用户区域"}
	ExceptionalOperatorsArea *string `json:"exceptional-operators-area,omitempty" xml:"exceptional-operators-area,omitempty"`
	// {"en":"Exceptional Request Method","zh_CN":"例外的请求方式"}
	ExceptionalRequest *string `json:"exceptional-request,omitempty" xml:"exceptional-request,omitempty"`
	// {"en":"The url matching mode supports fuzzy regularization. If all matches, the input parameters can be configured as:","zh_CN":"url匹配模式，支持正则，客户入参参考：.*\n对于匹配到的URL进行内容重定向"}
	PathPattern *string `json:"path-pattern,omitempty" xml:"path-pattern,omitempty"`
	// {"en":"Matching conditions: specify common types, optional values are all or homepage 1. all: all files 2. homepage: home page","zh_CN":"匹配条件：指定常用类型，可选值为all或homepage 1. all：全部文件 2. homepage：首页"}
	CustomPattern *string `json:"custom-pattern,omitempty" xml:"custom-pattern,omitempty"`
	// {"en":"Request Method","zh_CN":"请求方式"}
	RequestWay *string `json:"request-way,omitempty" xml:"request-way,omitempty"`
	// {"en":"Indicates the priority execution order of multiple sets of redirected content by the customer. The higher the number, the higher the priority.\nWhen adding a new configuration item, the default is 10","zh_CN":"表示客户多组重定向内容的优先执行顺序。数字越大，优先级越高。\n新增配置项时，不传默认为 10"}
	Priority *string `json:"priority,omitempty" xml:"priority,omitempty"`
	// {"en":"UA","zh_CN":"UA"}
	Ua *string `json:"ua,omitempty" xml:"ua,omitempty"`
	// {"en":"directory","zh_CN":"目录"}
	Directory *string `json:"directory,omitempty" xml:"directory,omitempty"`
	// {"en":"Matching condition: Exception request header","zh_CN":"匹配条件：例外的请求头"}
	ExceptionRequestHeader *string `json:"exception-request-header,omitempty" xml:"exception-request-header,omitempty"`
	// {"en":"Exceptional UA","zh_CN":"例外的UA"}
	ExceptionalUa *string `json:"exceptional-ua,omitempty" xml:"exceptional-ua,omitempty"`
	// {"en":"Matching condition: Request header","zh_CN":"匹配条件：请求头"}
	RequestHeader *string `json:"request-header,omitempty" xml:"request-header,omitempty"`
	// {"en":"Exceptional url matching mode, except for certain URLs: such as abc.jpg, no content redirection\nCustomer reference: ^https?://[^/]+/.*\.m3u8","zh_CN":"例外的url匹配模式，某些URL除外：如abc.jpg，不做内容重定向\n客户入参参考：^https?://[^/]+/.*\.m3u8"}
	ExceptPathPattern *string `json:"except-path-pattern,omitempty" xml:"except-path-pattern,omitempty"`
	// {"en":"Configuration item: old url\nIndicates the protocol mode before rewriting (that is, the object that needs to be rewritten), such as: ^https://([^/]+/.*)","zh_CN":"配置项：旧url\n表示改写前的协议方式（即需要改写的对象），如：^https://([^/]+/.*)\n如果是回源协议改写，则表示客户请求的原始url，配套的参数after-value，表示客户请求需要转换的回源请求。"}
	BeforeValue      *string `json:"before-value,omitempty" xml:"before-value,omitempty"`
	RewriteDirection *string `json:"rewrite-direction,omitempty" xml:"rewrite-direction,omitempty"`
	RewriteMethod    *string `json:"rewrite-method,omitempty" xml:"rewrite-method,omitempty"`
	RewriteType      *string `json:"rewrite-type,omitempty" xml:"rewrite-type,omitempty"`
}
type AddCdnDomainRequestHttp2Setting struct {
	// {"en":"Enable http2.0. The optional values are true and false. If it is empty, the default value is false. True means http2.0 is on; false means http2.0 is off.","zh_CN":"开启http2.0，可选值为true和false，为空时默认为false。true表示开启http2.0；false表示关闭http2.0"}
	EnableHttp2 *string `json:"enable-http2,omitempty" xml:"enable-http2,omitempty"`
	// {"en":"Back-to-origin protocol, the optional value is\nhttp1.1: Use the HTTP1.1 protocol version to back to source. if not filled, use it as default.\nfollow-request: Same as client request protocol\nhttp2.0: Use the HTTP2.0 protocol. version to back to source.","zh_CN":"回源协议，可选值为\nhttp1.1：使用HTTP1.1协议版本回源，不填时默认该协议\nfollow-request：跟随客户端请求协议\nhttp2.0：使用HTTP2.0协议版本回源（点播下载直播产品不支持H2回源）"}
	BackToOriginProtocol *string `json:"back-to-origin-protocol,omitempty" xml:"back-to-origin-protocol,omitempty"`
}
type AddCdnDomainRequestBackToOriginRewriteRule struct {
	// {"en":"The specified protocol is either internal or https.","zh_CN":"改写后的回源协议，可选值：internal、https"}
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// {"en":"If the protocol is internal, the default is 80. If the protocol is https, the default is 443","zh_CN":"改写后的回源端口，若protocol为http时，默认为80，若protocol为https时，默认为443"}
	Port *string `json:"port,omitempty" xml:"port,omitempty"`
}
type AddCdnDomainRequestHeaderModifyRules struct {
	// {"en":"The url matching mode supports fuzzy regularization. If all matches, the input parameters can be configured as:","zh_CN":"url匹配模式，支持正则，如果是全部匹配，入参可以配置为：.*"}
	PathPattern *string `json:"path-pattern,omitempty" xml:"path-pattern,omitempty"`
	// {"en":"Exception url matching pattern, support regular. Example:","zh_CN":"例外的url匹配模式，支持正则。 入参参考："}
	ExceptPathPattern *string `json:"except-path-pattern,omitempty" xml:"except-path-pattern,omitempty"`
	// {"en":"Matching conditions: specify common types, optional values are all or homepage. 1. all: all files 2. homepage: home page","zh_CN":"匹配条件：指定常用类型，可选值为all或homepage 1. all：全部文件 2. homepage：首页"}
	CustomPattern *string `json:"custom-pattern,omitempty" xml:"custom-pattern,omitempty"`
	// {"en":"Matching conditions: file type, please separate by semicolon, optional values: gif png bmp jpeg jpg html htm shtml mp3 wma flv mp4 wmv zip exe rar css txt ico js swf m3u8 xml f4m bootstarp ts.","zh_CN":"匹配条件：文件类型，多个请以英文;分隔，可选值：gif png bmp jpeg jpg html htm shtml mp3 wma flv mp4 wmv zip exe rar css txt ico js swf m3u8 xml f4m bootstarp ts"}
	FileType *string `json:"file-type,omitempty" xml:"file-type,omitempty"`
	// {"en":"Matching condition: Custom file type, separate by semicolon.","zh_CN":"匹配条件：自定义文件类型，多个请以英文分号分隔。"}
	CustomFileType *string `json:"custom-file-type,omitempty" xml:"custom-file-type,omitempty"`
	// {"en":"Directory","zh_CN":"目录"}
	Directory *string `json:"directory,omitempty" xml:"directory,omitempty"`
	// {"en":"Matching Condition: Specify URL.\nThe input parameter does not support the URI format starting with internal(s)://","zh_CN":"匹配条件：指定URL\n入参不支持含http(s):// 开头的URI格式"}
	SpecifyUrl *string `json:"specify-url,omitempty" xml:"specify-url,omitempty"`
	// {"en":"The matching request method, the optional values are: GET, POST, PUT, HEAD, DELETE, OPTIONS, separate by semicolons.","zh_CN":"匹配的请求方式，可选值为：GET、POST、PUT、HEAD、DELETE、OPTIONS，多个请以英文分号分隔"}
	RequestMethod *string `json:"request-method,omitempty" xml:"request-method,omitempty"`
	// {"en":"The control direction of the internal header, the optional value is cache2visitor/cache2origin/visitor2cache/origin2cache, single-select.\nCache2origin refers to the source direction---corresponding to the configuration item return source request;\nCache2visitor refers to the direction of the client back - the corresponding configuration item returns to the client response;\nVisitor2cache refers to receiving client requests\nOrigin2cache refers to the receiving source response","zh_CN":"http头的控制方向，可选值为cache2visitor/cache2origin/visitor2cache/origin2cache，单选。\ncache2origin是指回源方向---对应配置项回源请求；\ncache2visitor是指回客户端方向—对应配置项回客户端应答；\nvisitor2cache是指接收客户端请求\norigin2cache是指接收源应答\n配置接收源应答方向，添加非CACHE control头，无法传递给客户端"}
	HeaderDirection *string `json:"header-direction,omitempty" xml:"header-direction,omitempty"`
	// {"en":"The control type of the internal header supports the addition and deletion of the internal header value. The optional value is add|set|delete, which is single-selected. Corresponding to the header-name and header-value parameters.\n1. Add: add a header\n2. Set: modify the header value\n3. Delete: delete the header\nNote: priority is delete > set > add","zh_CN":"http头的控制类型，支持http头部的增删改，可选值为add|set|delete，单选。对应header-name、header-value参数\n1. add：表示新增一个头部，头部名称为header-name，头部值为header-value\n2. set：表示修改指定头部header-name的值为header-value\n3. delete：表示删除头部，header-name可同时配置多个\n注意：优先级delete>set>add。当源站有对应响应头，则按源站响应的头部响应给客户端，此处新增的无效。"}
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// {"en":"Http header regular match, optional value: true / false.\nTrue: indicates that the value of the header-name is handled as a regular match.\nFalse: indicates that the value of the header-name is processed according to the actual parameters, and no regular match is made.\nDo not pass the default is false","zh_CN":"http头正则匹配，可选值：true/false。\ntrue：表示对header-name的值按正则匹配方式处理\nfalse:表示对header-name的值按实际入参处理，不做正则匹配。\n不传默认是false"}
	AllowRegexp *string `json:"allow-regexp,omitempty" xml:"allow-regexp,omitempty"`
	// {"en":"Http header name, add or modify the internal header, only one is allowed; delete the internal header to allow multiple entries, separated by a semicolon ';'.\nNote: The operation of the special internal header is limited, and the internal header and operation type of the operation are allowed.\nThis item is required and cannot be empty\nWhen the action is add: indicates that the header-name header is added.\nWhen the action is set: modify the header-name header\nWhen the action is delete: delete the header-name header","zh_CN":"http头名称，新增或修改http头，只允许输入一个；删除http头允许输入多个，以分号“;”隔开。\n1.当action为add：表示新增这个header-name头部\n2.当action为set：修改这个header-name头部的值\n3.当action为delete：删除这个header-name头部\n\n注意：对特殊http头的操作是受限的，允许操作的http头及操作类型请参看【概览】-【附件2： header操作】"}
	HeaderName *string `json:"header-name,omitempty" xml:"header-name,omitempty"`
	// {"en":"The value corresponding to the HTTP header field, for example: mytest.example.com\nNote:\n1. When the action is add or set, the input parameter must be passed a value\n2. When the action is delete, the input parameter is not passed\nSupport to get the value of specified variable by keyword, such as client IP, including:\nKey words: meaning\n#timestamp: current time, timestamp as 1559124945\n#request-host: host in the request header\n#request-url: request url, which contains the full path of the protocol domain name, etc., such as http://aaa.aa.com/a.html\n#request-uri: request uri, relative path format, such as /index.html\n#origin- IP: return source IP\n#cache-ip: edge node IP\n#server-ip: external service IP\n#client-ip: client IP, or visitor IP\n#response-header{XXX} : get the value in the response header, such as #response-header{etag}, get the etag value in response-header\n#header{XXX} : to get the value in the HTTP header of the request, such as #header{user-agent}, is to get the user-agent value in the header\n#cookie{XXX} : get the value in the cookie, such as #cookie{account}, is to get the value of the account set in the cookie","zh_CN":"http头域对应的值，例如：mytest.example.com\n注意：\n1. 当action为add或set时，该入参必须传值\n2. 当action为delete时，该入参不用传\n支持通过关键字获取指定变量值，如客户端ip，包含如下：\n关键字：含义\n#timestamp：当前时间，时间戳如1559124945\n#request-host：请求头中的HOST\n#request-url：请求url，包含协议域名等的全路径，如http://aaa.aa.com/a.html\n#request-uri：请求uri，相对路径格式，如/index.html\n#origin-ip：回源IP\n#cache-ip：边缘节点IP\n#server-ip：对外服务IP\n#client-ip：客户端IP，即访客IP\n#response-header{xxx}：获取响应头中的值，如#response-header{etag}，获取response-header中的etag值\n#header{xxx}：获取请求的http header中的值，如#header{User-Agent}，是获取header中的User-Agent值\n#cookie{xxx}：获取cookie中的值，如#cookie{account}，是获取cookie中设置的account的值"}
	HeaderValue *string `json:"header-value,omitempty" xml:"header-value,omitempty"`
	// {"en":"The original value corresponding to the HTTP header field","zh_CN":"http头域对应的原始值"}
	HeaderValueOld *string `json:"header-value-old,omitempty" xml:"header-value-old,omitempty"`
	// {"en":"Match request header, header values support regular, header and header values separated by Spaces, e.g. : Range bytes=[0-9]{9,}","zh_CN":"2匹配请求头，头部值支持正则，头和头部值用空格隔开，如：Range bytes=[0-9]{9,}"}
	RequestHeader *string `json:"request-header,omitempty" xml:"request-header,omitempty"`
	// {"en":"Indicates the priority of execution order for multiple sets of configurations. A higher number indicates higher priority. If no parameters are passed, the default value is 10 and cannot be cleared.","zh_CN":"表示客户多组配置的优先执行顺序。数字越大，优先级越高。 不传参默认为10，不可清空"}
	Priority *string `json:"priority,omitempty" xml:"priority,omitempty"`
	// {"en":"Exception file type.","zh_CN":"例外的文件类型"}
	ExceptFileType *string `json:"except-file-type,omitempty" xml:"except-file-type,omitempty"`
	// {"en":"Exception directory.","zh_CN":"例外的目录"}
	ExceptDirectory *string `json:"except-directory,omitempty" xml:"except-directory,omitempty"`
	// {"en":"Exception request method.","zh_CN":"例外的请求方式"}
	ExceptRequestMethod *string `json:"except-request-method,omitempty" xml:"except-request-method,omitempty"`
	// {"en":"Exception request header.","zh_CN":"例外的请求头"}
	ExceptRequestHeader *string `json:"except-request-header,omitempty" xml:"except-request-header,omitempty"`
}
type AddCdnDomainRequestCacheBehaviors struct {
	// {"en":"The url matching mode supports fuzzy regularization. If all matches, the input parameters can be configured as: *","zh_CN":"url匹配模式，支持正则，如果是全部匹配，入参可以配置为：*"}
	PathPattern *string `json:"path-pattern,omitempty" xml:"path-pattern,omitempty"`
	// {"en":"Exceptional url matching mode, except for some URLs: such as abc.jpg, do not do anti-theft chain function\nE.g: ^https?://[^/]+/.*\.m3u8","zh_CN":"例外的url匹配模式，某些URL除外：如abc.jpg，不做内容重定向\n客户入参参考：^https?://[^/]+/.*\.m3u8"}
	ExceptPathPattern *string `json:"except-path-pattern,omitempty" xml:"except-path-pattern,omitempty"`
	// {"en":"Specify common types: Select the domain name that requires the cache  to be all files or the home page. :\nE.g:\nAll: all files\nHomepage: homepage","zh_CN":"指定常用类型：选择缓存域名的是全部文件还是首页。入参参考值：\nall：全部文件\nhomepage：首页"}
	CustomPattern *string `json:"custom-pattern,omitempty" xml:"custom-pattern,omitempty"`
	// {"en":"File Type: Specify the file type for cache settings.\nFile types include: gif png bmp jpeg jpg html htm shtml mp3 wma flv mp4 wmv zip exe rar css txt ico js swf\nIf you need all types, pass all directly. Multiples are separated by semicolons, and all and specific file types cannot be configured at the same time.","zh_CN":"文件类型：指定需要缓存的文件类型。\n文件类型包括：gif png bmp jpeg jpg html htm shtml mp3 wma flv mp4 wmv zip exe rar css txt ico js swf\n如果需要全部类型，则直接传all。多个以分号隔开，all和具体文件类型不能同时配置。"}
	FileType *string `json:"file-type,omitempty" xml:"file-type,omitempty"`
	// {"en":"Custom file type: Fill in the appropriate identifiable file type according to your needs outside of the specified file type. Can be used with file-type. If the file-type is also configured, the actual file type is the sum of the two parameters.","zh_CN":"自定义文件类型：在指定文件类型外根据自身需求，填写适当的可识别文件类型。可以搭配file-type使用。如果file-type也有配置，实际生效的文件类型是两个入参的总和"}
	CustomFileType *string `json:"custom-file-type,omitempty" xml:"custom-file-type,omitempty"`
	// {"en":"Specify URL cache: Specify url according to requirements for cache\nINS format does not support URI format with internal(s)://","zh_CN":"指定URL缓存：根据需求指定url进行缓存\n入参不支持含http(s):// 开头的URI格式"}
	SpecifyUrlPattern *string `json:"specify-url-pattern,omitempty" xml:"specify-url-pattern,omitempty"`
	// {"en":"Directory: Specify the directory cache.\nEnter a legal directory format. Multiple separated by semicolons","zh_CN":"目录：指定目录缓存。\n输入合法的目录格式。多个以英文分号隔开"}
	Directory *string `json:"directory,omitempty" xml:"directory,omitempty"`
	// {"en":"Cache Time: Set the time corresponding to the cache object. Input Parameters format: integer, set to 0 if no cache is used. There is no upper limit on the cache time rule. The time is set attuned to the customer's own needs. If the customer feels that some of the files does not change frequently, then the setting is longer. For example, the text class js, css, html, etc. can be set shorter, the picture, video and audio classes can be set longer (because the cache time will be replaced by the new file due to the file heat algorithm, the suggestion is that the length should not exceed one month)If you want to modify the caching rules, this item is required.","zh_CN":"缓存时间：设置缓存对象对应的时间。入参格式：整数，不缓存设置为0。缓存时间理论上没有上限限制，这个时间根据客户自身的需求设定，如果客户觉得其中一些文件，变更不频繁，那么就设置长一点。例如，文本类的js，css，html等可以设置得短一些，图片、视频音频类的可以设置的长一点（因为缓存时间会因文件热度算法，旧文件会被新文件替换掉，最长建议不要超过一个月）如果要修改缓存规则，此项必填"}
	CacheTtl *string `json:"cache-ttl,omitempty" xml:"cache-ttl,omitempty"`
	// {"en":"Ignore the source station does not cache the header. The optional values are true and false, which are used to ignore the two configurations of cache-control in the request header (private, no-cache) and the Authorization set by the client.\nThe ture indicates that the source station's settings for the three are ignored. Enables resources to be cached on the service node in the form of cache-control: public, and then our nodes can cache this type of resource and provide acceleration services.\nFalse means that when the source station sets cache-control: private, cache-control: no-cache for a resource or specifies to cache according to authorization, our service node will not cache such files.","zh_CN":"忽略源站不缓存头。可选值为true和false，用于忽略请求头中cache-control的两种配置（private，no-cache）和客户端设置的Authorization。\nture表示会忽略掉源站对于这三者的设定。使得资源能够以cache-control: public的方式缓存在服务节点上，然后我们的节点才能缓存这种类型的资源，提供加速服务。\nfalse表示当源站对某种资源设定了cache-control: private,cache-control:no-cache或指定根据authorization进行缓存时，我们的服务节点将不会对此类文件进行缓存。"}
	IgnoreCacheControl *string `json:"ignore-cache-control,omitempty" xml:"ignore-cache-control,omitempty"`
	// {"en":"Respect the server: Accelerate whether to prioritize the source cache time.\nOptional values: true and false\nTrue: indicates that the server is time-first\nFalse: The cache time of the CDN configuration takes precedence.","zh_CN":"尊重服务端：加速是否要按源站缓存时间优先。\n可选值：true和false\ntrue：表示重服务端时间优先\nfalse:CDN配置的缓存时间优先"}
	IsRespectServer *string `json:"is-respect-server,omitempty" xml:"is-respect-server,omitempty"`
	// {"en":"Ignore case, the optional value is true or false, true means to ignore case; false means not to ignore case;\nWhen adding a new configuration item, the default is not true.","zh_CN":"忽略大小写，可选值为true或false，true表示忽略大小写；false表示不忽略大小写；\n新增配置项时，不传默认为 true"}
	IgnoreLetterCase *string `json:"ignore-letter-case,omitempty" xml:"ignore-letter-case,omitempty"`
	// {"en":"Reload processing rules, optional: ignore or if-modified-since\nIf-modified-since: indicates that you want to convert to if-modified-since\nIgnore: means to ignore client refresh","zh_CN":"reload处理规则，可选项：ignore或者if-modified-since\nif-modified-since：表示要转成if-modified-since\nignore:表示忽略客户端刷新"}
	ReloadManage *string `json:"reload-manage,omitempty" xml:"reload-manage,omitempty"`
	// {"en":"Indicates the priority execution order of multiple sets of redirected content by the customer. The higher the number, the higher the priority.\nWhen adding a new configuration item, the default is 10","zh_CN":"表示客户多组重定向内容的优先执行顺序。数字越大，优先级越高。\n新增配置项时，不传默认为 10\n如果传了值，不能为空"}
	Priority *string `json:"priority,omitempty" xml:"priority,omitempty"`
	// {"en":"You can set it 'true' to cache\nignoring the internal header 'Authentication'.  If it is empty, the header is not ignored by default.","zh_CN":"忽略鉴权头部Authentication，可选值为true和false。默认为不忽略。"}
	IgnoreAuthenticationHeader *string `json:"ignore-authentication-header,omitempty" xml:"ignore-authentication-header,omitempty"`
	// {"en":"UA","zh_CN":"UA"}
	Ua *string `json:"ua,omitempty" xml:"ua,omitempty"`
	// {"en":"Exceptional UA","zh_CN":"例外的ua"}
	ExceptionUa *string `json:"exception-ua,omitempty" xml:"exception-ua,omitempty"`
	// {"en":"Specify URI match pattern.\nE.g:\nexact: exact match\nparameter-ignoring: parameter ignoring match","zh_CN":"指定URI匹配模式，可选值：exact：精准匹配、parameter-ignoring：忽略参数匹配"}
	UriMatchPattern *string `json:"uri-match-pattern,omitempty" xml:"uri-match-pattern,omitempty"`
	// {"en":"Cache Time unit: Set the time unit corresponding to the cache object: such as s, m, h, d. If no unit is entered, the default is seconds.","zh_CN":"缓存时间单位：设置缓存对象对应的时间单位：比如s、m、h、d。不输入单位默认是秒"}
	CacheUnit *string `json:"cache-unit,omitempty" xml:"cache-unit,omitempty"`
}
type AddCdnDomainRequestOriginRulesRewrites struct {
	// {"en":"The URL matching mode supports regularization. If all matches are made, the input can be configured as:.*","zh_CN":"url匹配模式，支持正则，如果是全部匹配，入参可以配置为：.*"}
	PathPattern *string `json:"path-pattern,omitempty" xml:"path-pattern,omitempty"`
	// {"en":"The protocol of URL matching mode, which is used with path-pattern, is supported by adding parameters: default is empty, blank is default is to support HTTP and HTTPS protocol before URL matching mode path is needed at the same time;\n\nHttp: URL matches pattern path with HTTP protocol\n\nHttps: URL matches pattern path with HTTPS protocol\n\nIgnore: URL matching mode path without protocol","zh_CN":"url匹配模式的协议，该配置项与path-pattern搭配使用；入参支持：默认为空，为空则默认为需要同时支持url匹配模式路径前支持http和https协议；\nhttp：url匹配模式路径前加上http协议\nhttps:url 匹配模式路径前加上HTTPS协议\nignore:url匹配模式路径前不加协议"}
	PathPatternHttp *string `json:"path-pattern-internal,omitempty" xml:"path-pattern-internal,omitempty"`
	// {"en":"Exceptional URL matching pattern in the same format as path pattern","zh_CN":"例外的url匹配模式，格式同pathPattern"}
	ExceptPathPattern *string `json:"except-path-pattern,omitempty" xml:"except-path-pattern,omitempty"`
	// {"en":"Exceptional URL matching mode protocol, which is used in conjunction with except-path-pattern; participation support: default is empty, blank is default is required to support both HTTP and HTTPS protocol before URL matching mode path;\n\nHttp: URL matches pattern path with HTTP protocol.\nHttps: URL matches pattern path with HTTPS protocol.\nIgnore: URL matching mode path without protocol.","zh_CN":"例外的url匹配模式的协议，该配置项与except-path-pattern搭配使用；入参支持：默认为空，为空则默认为需要同时支持url匹配模式路径前支持http和https协议；\nhttp：url匹配模式路径前加上http协议\nhttps:url 匹配模式路径前加上HTTPS协议\nignore:url匹配模式路径前不加协议"}
	ExceptPathPatternHttp *string `json:"except-path-pattern-internal,omitempty" xml:"except-path-pattern-internal,omitempty"`
	// {"en":"Ignore case or not: the allowable values are true and false, and the default is Ignore","zh_CN":"是否忽略大小写：允许值为true和false，默认为忽略"}
	IgnoreLetterCase *string `json:"ignore-letter-case,omitempty" xml:"ignore-letter-case,omitempty"`
	// {"en":"Back-source information, you can enter IP or domain name.\nThat is, customer source IP or domain name","zh_CN":"回源信息，可以输入ip或者域名\n即客户源站IP或域名"}
	OriginInfo *string `json:"origin-info,omitempty" xml:"origin-info,omitempty"`
	// {"en":"Represents the priority execution order of the customer's multi-group redirected content. The bigger the number, the higher the priority.","zh_CN":"表示客户多组重定向内容的优先执行顺序。数字越大，优先级越高。\n新增配置项时，不传默认为 10\n如果传了值，不能为空"}
	Priority *string `json:"priority,omitempty" xml:"priority,omitempty"`
	// {"en":"Back source host,that support to enter domain names;\nExample: The backsource host of domain name A configures domain name B. When the A domain name requests the source, the requested URL uses the B domain name instead of the A domain name.","zh_CN":"回源host,支持入参域名；\n示例：域名A的回源host配置了域名B。当A域名请求的回源的时候，请求的url上用B域名代替A域名&nbsp;"}
	OriginHost *string `json:"origin-host,omitempty" xml:"origin-host,omitempty"`
	// {"en":"Pre-rewrite uri. That is, the original request URI for user access. Support regular configuration","zh_CN":"改写前的uri.&nbsp;即用户访问的原始请求uri&nbsp;。支持正则配置"}
	BeforeRewritedUri *string `json:"before-rewrited-uri,omitempty" xml:"before-rewrited-uri,omitempty"`
	// {"en":"The rewritten uri, the request URI configured before-rewrited-uri, is retrieved with the rewritten uri. Rewrite the source path. Support regular configuration","zh_CN":"改写后的uri,即将&nbsp;before-rewrited-uri配置的请求uri，用改写后的uri回源。实现回源路径改写。支持正则配置"}
	AfterRewritedUri *string `json:"after-rewrited-uri,omitempty" xml:"after-rewrited-uri,omitempty"`
}
type AddCdnDomainRequestChangeServers struct {
	// {"en":"If it is a universal domain name, set it to a universal domain name, for example,.56.com.","zh_CN":"如果是泛域名，需要填写为泛域名，例如：*.56.com"}
	TargetServer *string `json:"target-server,omitempty" xml:"target-server,omitempty"`
}

type DeleteApiDomainServiceRequest struct {
	// {"en":"Accelerated domain name, choose one from domain-id. Accelerate the CertificateID of the domain name in the systemNote:1. See the url in the request example, 123344 for domain-id. 2.After the domain name is successfully submitted, the location access url in the return parameter can be queried to the domain-id of the domain name; You can also query domain-id through the Get domain Configuration and Get domain List interfaces","zh_CN":"加速域名与domain-id二选一。\ndomain-id：加速域名在系统中对应的ID\ndomain-name：加速的域名\n注意：\n1、参看请求示例中的url，123344对应的就是domain-id\n2、创建域名成功提交后，返回参数中的location访问url中，能够查询到域名对应的domain-id；也可以通过【获取域名配置】和【获取域名列表】接口查询到domain-id"}
	DomainName *string `json:"domainName,omitempty" xml:"domainName,omitempty" require:"true"`
	// {"en":"Accelerated domain name, choose one from domain-id. Accelerate the CertificateID of the domain name in the systemNote:1. See the url in the request example, 123344 for domain-id. 2. After the domain name is successfully submitted, the location access url in the return parameter can be queried to the domain-id of the domain name; You can also query domain-id through the Get domain Configuration and Get domain List interfaces","zh_CN":"加速域名与domain-id二选一。\ndomain-id：加速域名在系统中对应的ID\ndomain-name：加速的域名\n注意：\n1、参看请求示例中的url，123344对应的就是domain-id\n2、创建域名成功提交后，返回参数中的location访问url中，能够查询到域名对应的domain-id；也可以通过【获取域名配置】和【获取域名列表】接口查询到domain-id"}
	DomainId *string `json:"domainId,omitempty" xml:"domainId,omitempty" require:"true"`
}

type RedirectResponse struct {
	// {"en":"the domain whoes need query config","zh_CN":"需要查询配置的域名"}
	DomainName *string `json:"domain-name,omitempty" xml:"domain-name,omitempty" require:"true"`
	// {"en":"the domain whoes need query config","zh_CN":"需要查询配置的域名id"}
	DomainId *string `json:"domain-id,omitempty" xml:"domain-id,omitempty" require:"true"`
	// {"en":"","zh_CN":""}
	RewriteRuleSettings []*RewriteRuleSettings `json:"rewrite-rule-settings,omitempty" xml:"rewrite-rule-settings,omitempty" require:"true" type:"Repeated"`
}

type GetAccountSummaryResponse struct {
	// {"en":"code","zh_CN":"请求结果状态码"}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"message","zh_CN":"请求结果信息"}
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty" require:"true"`
	// {"en":"","zh_CN":"请求结果的详细数据"}
	Data *GetAccountSummaryResponseData `json:"data,omitempty" xml:"data,omitempty" require:"true" type:"Struct"`
}

type GetAccountSummaryResponseData struct {
	// {"en":"Maximum number of user groups to be created","zh_CN":"允许创建用户组最大数量"}
	GroupsQuota *int `json:"groupsQuota,omitempty" xml:"groupsQuota,omitempty" require:"true"`
	// {"en":"Number of user groups","zh_CN":"用户组数量"}
	Groups *int `json:"groups,omitempty" xml:"groups,omitempty" require:"true"`
	// {"en":"Maximum number of custom Policies allowed to be created","zh_CN":"允许创建自定义策略的最大数量"}
	PoliciesQuota *int `json:"policiesQuota,omitempty" xml:"policiesQuota,omitempty" require:"true"`
	// {"en":"Number of custom policies","zh_CN":"自定义策略数量"}
	Policies *int `json:"policies,omitempty" xml:"policies,omitempty" require:"true"`
	// {"en":"Maximum number of permission policy versions","zh_CN":"权限策略版本的最大数量"}
	VersionPolicyQuota *int `json:"versionPolicyQuota,omitempty" xml:"versionPolicyQuota,omitempty" require:"true"`
	// {"en":"Maximum number of sub-users allowed to create","zh_CN":"允许创建的子用户最大数量"}
	UsersQuota *int `json:"usersQuota,omitempty" xml:"usersQuota,omitempty" require:"true"`
	// {"en":"Number of sub-users","zh_CN":"子用户数量"}
	Users *int `json:"users,omitempty" xml:"users,omitempty" require:"true"`
}

type RewriteRuleSettings struct {
	// {"en":"Configuration item: new url\nIndicates the protocol method after rewriting, such as: http://$1","zh_CN":"配置项：新url\n表示改写后的协议方式，如：http://$1"}
	AfterValue *string `json:"after-value,omitempty" xml:"after-value,omitempty" require:"true"`
	// {"en":"gif png bmp jpeg jpg html htm shtml mp3 wma flv mp4 wmv zip exe rar css txt ico js swf m3u8 xml f4m bootstarp ts","zh_CN":"匹配条件：文件类型，多个请以英文;分隔，可选值：gif png bmp jpeg jpg html htm shtml mp3 wma flv mp4 wmv zip exe rar css txt ico js swf m3u8 xml f4m bootstarp ts"}
	FileType *string `json:"file-type,omitempty" xml:"file-type,omitempty" require:"true"`
	// {"en":"Region","zh_CN":"用户区域"}
	OperatorsArea *string `json:"operators-area,omitempty" xml:"operators-area,omitempty" require:"true"`
	// {"en":"Ignore case, the optional value is true or false, true means to ignore case; false means not to ignore case;\nWhen adding a new configuration item, the default is not true.\nIf the client passes a null value: such as <ignore-letter-case></ignore-letter-case>, the configuration is cleared.","zh_CN":"忽略大小写，可选值为true或false，true表示忽略大小写；false表示不忽略大小写；\n新增配置项时，不传默认为 true\n如果客户传了空值：如<ignore-letter-case></ignore-letter-case>，则表示清空配置"}
	IgnoreLetterCase *string `json:"ignore-letter-case,omitempty" xml:"ignore-letter-case,omitempty" require:"true"`
	// {"en":"Exceptional region","zh_CN":"例外的用户区域"}
	ExceptionalOperatorsArea *string `json:"exceptional-operators-area,omitempty" xml:"exceptional-operators-area,omitempty" require:"true"`
	// {"en":"Exceptional Request Method","zh_CN":"例外的请求方式"}
	ExceptionalRequest *string `json:"exceptional-request,omitempty" xml:"exceptional-request,omitempty" require:"true"`
	// {"en":"The url matching mode supports fuzzy regularization. If all matches, the input parameters can be configured as:","zh_CN":"url匹配模式，支持正则,  .*：匹配所有文件\n客户入参参考：.*\n对于匹配到的URL进行内容重定向"}
	PathPattern *string `json:"path-pattern,omitempty" xml:"path-pattern,omitempty" require:"true"`
	// {"en":"Matching conditions: specify common types, optional values are all or homepage 1. all: all files 2. homepage: home page","zh_CN":"匹配条件：指定常用类型，可选值为all或homepage 1、all：全部文件 2、homepage：首页"}
	CustomPattern *string `json:"custom-pattern,omitempty" xml:"custom-pattern,omitempty" require:"true"`
	// {"en":"Request Method","zh_CN":"请求方式"}
	RequestWay *string `json:"request-way,omitempty" xml:"request-way,omitempty" require:"true"`
	// {"en":"Indicates the priority execution order of multiple sets of redirected content by the customer. The higher the number, the higher the priority.\nWhen adding a new configuration item, the default is 10","zh_CN":"表示客户多组重定向内容的优先执行顺序。数字越大，优先级越高。\n新增配置项时，不传默认为 10"}
	Priority *string `json:"priority,omitempty" xml:"priority,omitempty" require:"true"`
	// {"en":"UA","zh_CN":"UA"}
	Ua *string `json:"ua,omitempty" xml:"ua,omitempty" require:"true"`
	// {"en":"directory","zh_CN":"目录"}
	Directory *string `json:"directory,omitempty" xml:"directory,omitempty" require:"true"`
	// {"en":"Redirection type; support for input:\nbefore: before the anti-theft chain\nafter: after the anti-theft chain","zh_CN":"重定向类型；支持入参：\nbefore：防盗链之前\nafter：防盗链之后"}
	RewriteType *string `json:"rewrite-type,omitempty" xml:"rewrite-type,omitempty" require:"true"`
	// {"en":"Rewrite the location where the content is generated. The input value is: Cache indicates the node;\nOther input formats are not supported at this time","zh_CN":"改写内容的生成位置。可输入值为：Cache表示节点；\n暂不支持其他入参格式"}
	PublishType *string `json:"publish-type,omitempty" xml:"publish-type,omitempty" require:"true"`
	// {"en":"Matching condition: Exception request header","zh_CN":"匹配条件：例外的请求头"}
	ExceptionRequestHeader *string `json:"exception-request-header,omitempty" xml:"exception-request-header,omitempty" require:"true"`
	// {"en":"Exceptional UA","zh_CN":"例外的UA"}
	ExceptionalUa *string `json:"exceptional-ua,omitempty" xml:"exceptional-ua,omitempty" require:"true"`
	// {"en":"Matching condition: Request header","zh_CN":"匹配条件：请求头"}
	RequestHeader *string `json:"request-header,omitempty" xml:"request-header,omitempty" require:"true"`
	// {"en":"Add a grid type identifier to indicate a specific group configuration when the client has multiple groups of configurations.","zh_CN":"添加grid类型标识，表示客户多组配置时，具体某组配置；data-id重复，已入参同个id最后一组为准生效"}
	DataId *string `json:"data-id,omitempty" xml:"data-id,omitempty" require:"true"`
	// {"en":"Exceptional url matching mode, except for certain URLs: such as abc.jpg, no content redirection\nCustomer reference: ^https?://[^/]+/.*\.m3u8","zh_CN":"例外的url匹配模式，某些URL除外：如abc.jpg，不做内容重定向\n客户入参参考：^https?://[^/]+/.*\.m3u8"}
	ExceptPathPattern *string `json:"except-path-pattern,omitempty" xml:"except-path-pattern,omitempty" require:"true"`
	// {"en":"Configuration item: old url\nIndicates the protocol mode before rewriting (that is, the object that needs to be rewritten), such as: ^https://([^/]+/.*)","zh_CN":"配置项：旧url\n表示改写前的协议方式（即需要改写的对象），如：^https://([^/]+/.*)"}
	BeforeValue *string `json:"before-value,omitempty" xml:"before-value,omitempty" require:"true"`
}

type UpdateCdnDomainRequest struct {
	// {"en":"The current version is 1.0.0.","zh_CN":"版本号"}
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// {"en":"The acceleration area of the acceleration domain, if the resource coverage needs to be limited according to the area, the acceleration area needs to be specified. When no acceleration area is specified, we will provide acceleration services with optimal resource coverage according to the service area opened by the customer. Multiple regions are separated by semicolons, and the supported regions are as follows: cn (Mainland China), am (Americas), emea (Europe, Middle East, Africa), apac (Asia-Pacific region).","zh_CN":"加速域名的加速区域，如果有需要根据区域限定资源覆盖时，才需要指定加速区域。未指定加速区域时，我们将按照客户开通的服务区域，以最优的资源覆盖提供加速服务。多个区域以分号分隔，支持配置的区域如下：cn（中国大陆）、am（美洲）、emea（欧洲、中东、非洲）、apac（亚太地区）"}
	ServiceAreas *string `json:"service-areas,omitempty" xml:"service-areas,omitempty"`
	// {"en":"If you need to share a CNAME between domains, you can use this parameter. This parameter is a unique label for a public CNAME. Domains with the same cname-label will have the same CNAME.\nNote:\n1. Domains with the same cname-label have the same coverage.\n2. Constraints of sharing a CNAME: consistent service-type, consistent certificate-id (if there is a certificate), consistent service-areas\n3. Multiple http domains can share a CNAME, multiple sni https domains can share a CNAME too.\n4. When a cname-label is used by a single domain, then the domain can be canceled acceleration. While a cname-label using by more then one domains, they can not be canceled acceleration.\n5. Support the purpose of modifying cname by modifying cname-label. )","zh_CN":"共用一级标签，若有多个加速域名需要共用一级域名，则可以使用该参数。即拥有相同cname-label的一组域名，共用一级cname。\n注意：\n1、拥有相同cname-label的域名共用一级cname，且有完全一致的dns覆盖\n2、共用一级的约束：加速类型一致(service-type)、证书id一致（certificate-id,如果有证书）、加速区域一致(service-areas)\n3、多个http域名可共用一级，多个sni https域名可共用一级\n4、单个域名使用cname-label时，域名可cancel；多个域名共用一级时，不允许cancel这些域名\n5、支持通过修改cname-label达到修改cname的目的。"}
	CnameLabel *string `json:"cname-label,omitempty" xml:"cname-label,omitempty"`
	// {"en":"Remarks, up to 1000 characters","zh_CN":"备注信息，最大限制1000个字符"}
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// {"en":"Cache file HOST.\nCache rules for caching HOST domain names and accelerated domain names must be consistent.","zh_CN":"缓存文件HOST。缓存HOST域名和加速域名的缓存规则必须一致。"}
	CacheHost *string `json:"cache-host,omitempty" xml:"cache-host,omitempty"`
	// {"en":"Pass the response header of client IP. The optional values are Cdn-Src-Ip, X-Forwarded-For and ori_X-Forwarded-For. The default value is Cdn-Src-Ip.","zh_CN":"传递客户端ip的响应头部，可选值为Cdn-Src-Ip、X-Forwarded-For、ori_X-Forwarded-For\n1） Cdn-Src-Ip： 回源头部名称为Cdn-Src-Ip，获取与节点进行建联的IP作为客户端IP传递回源。\n2） X-Forwarded-For： 回源头部名称为X-Forwarded-For，携带的客户端IP值是Cdn-Src-Ip获取到的建联IP。\n3） ori_X-Forwarded-For：客户端请求CDN节点时会自带X-Forwarded-For，则CDN透传此头部和值回源。"}
	HeaderOfClientip *string `json:"header-of-clientip,omitempty" xml:"header-of-clientip,omitempty"`
	// {"en":"Back-to-origin policy setting, which is used to set the origin site information and the back-to-origin policy of the accelerated domain name","zh_CN":"回源策略设置，用于设置加速域名的源站信息和回源策略"}
	OriginConfig *UpdateCdnDomainRequestOriginConfig `json:"origin-config,omitempty" xml:"origin-config,omitempty" type:"Struct"`
	// {"en":"Live domain configuration, used to set the push and pull domain of live streaming.","zh_CN":"直播域名配置，用于设置直播加速域名的推拉流"}
	LiveConfig *UpdateCdnDomainRequestLiveConfig `json:"live-config,omitempty" xml:"live-config,omitempty" type:"Struct"`
	// {"en":"SSL settings, to bind a certificate with the accelerated domain. You can use the interface [AddCertificate] to upload your certificates. If you want to modify a certificate, please use the interface: [UpdateCertificate].","zh_CN":"ssl证书设置，用于设置加速域名的ssl证书配置。上传证书请使用接口：【新增证书V2】；若要修改证书，请使用接口：【修改证书V2】。"}
	Ssl *UpdateCdnDomainRequestSsl `json:"ssl,omitempty" xml:"ssl,omitempty" type:"Struct"`
	// {"en":"Cache policy settings are for setting cache rules for accelerated domain names","zh_CN":"缓存规则设置，用于设置加速域名的缓存规则,请使用新接口：修改缓存时间配置接口"}
	CacheBehaviors []*UpdateCdnDomainRequestCacheBehaviors `json:"cache-behaviors,omitempty" xml:"cache-behaviors,omitempty" type:"Repeated"`
	// {"en":"Livestream domain settings. Set the publishing point of the live push-pull domain.\nnote:\n1. The pull stream and the corresponding push stream domain must be configured with the same publishing point.\n2. If you are not going to modify the publishing point, please do not pass this param.\n3. The publishing point adopts the overlay update. Each time you modify, you need to submit all the publishing points. You cannot submit only the parts that need to be modified.","zh_CN":"设置直播推拉流域名的发布点\n注意：\n1、拉流和对应的推流域名，必须配置相同的发布点；\n2、不想修改发布点时，不要传入该节点及以下入参；\n3、发布点采用覆盖式更新，每次修改时，需要提交全部发布点，不能仅提交需要修改的部分。"}
	PublishPoints []*UpdateCdnDomainRequestPublishPoints `json:"publish-points,omitempty" xml:"publish-points,omitempty" type:"Repeated"`
}

type UpdateCdnDomainRequestOriginConfig struct {
	// {"en":"Origin address, which can be an IP or domain name.\n1. Multiple IPs are supported, separated by semicolons.\n2. Only one domain name is allowed. IP and domain name cannot exist at the same time.\n3. The length cannot exceed 500 characters.\n4. The number of IPs cannot exceed 15.","zh_CN":"回源地址，可以是IP或域名。\n1、IP以分号分隔，支持多个。\n2、域名只能输入一个。IP与域名不能同时输入。\n3、限制最大不能超过500个字符长度。\n4、IP最多15个。"}
	OriginIps *string `json:"origin-ips,omitempty" xml:"origin-ips,omitempty"`
	// {"en":"","zh_CN":""}
	AdvOriginConfigs *UpdateCdnDomainRequestOriginConfigAdvOriginConfigs `json:"adv-origin-configs,omitempty" xml:"adv-origin-configs,omitempty" type:"Struct"`
	// {"en":"The Origin HOST for changing the HOST field in the return source HTTP request header. It should be domain name or IP format. For domain name, each segement separated by a dot, does not exceed 62 characters, the total length should not exceed 128 characters.","zh_CN":"回源HOST，用于更改回源HTTP请求头中的HOST字段。支持格式为域名或ip。\n注意：必须符合ip/域名格式规范。如果是域名，则域名每段（点号分隔）长度小于等于62，域名总长度小于等于128。"}
	DefaultOriginHostHeader *string `json:"default-origin-host-header,omitempty" xml:"default-origin-host-header,omitempty"`
	// {"en":"Origin port.","zh_CN":"回源请求端口。"}
	OriginPort *string `json:"origin-port,omitempty" xml:"origin-port,omitempty"`
}

type UpdateCdnDomainRequestLiveConfig struct {
	// {"en":"Source station IP. When the stream-type is pull, at least one of the source station IP and the companion push stream domain name is not empty.\n1. If it is a push-pull flow package, fill in 127.0.0.1, and the system will also default to 127.0.0.1.\n2. If it is directly returning to the source, fill in the source IP of the source pull stream.","zh_CN":"源站IP，当stream-type为pull时，源站IP和配套推流域名至少一个不为空。\n1、如果是推拉流配套，则填写127.0.0.1，不传系统也默认为127.0.0.1\n2、如果是直接回源拉流，则填写回源拉流的源站IP"}
	OriginIps *string `json:"origin-ips,omitempty" xml:"origin-ips,omitempty"`
	// {"en":"A matching push domain name is used to set up a current domain name corresponding to the live streaming domain name. When the stream-type is pull, the source station IP and the supporting current domain name are at least one empty; when stream-type is push, it does not need to be introduced.","zh_CN":"配套推流域名，用于设置直播拉流域名对应的推流域名，当stream-type为pull时，源站IP和配套推流域名至少一个不为空；当stream-type为push时，无需传入。"}
	OriginPushHost *string `json:"origin-push-host,omitempty" xml:"origin-push-host,omitempty"`
}

type UpdateCdnDomainRequestSsl struct {
	// {"en":"Use a certificate, and the optional values are true and false, true means using this certificate, false means not using the certificate.","zh_CN":"使用证书，可选值为true和false，true表示使用证书，false表示不使用证书"}
	UseSsl *string `json:"use-ssl,omitempty" xml:"use-ssl,omitempty"`
	// {"en":"Use sni certificate, and the optional values are true and false, true means using sni certificate, false means using shared certificate (not supported)","zh_CN":"使用sni证书，可选值为true和false，true表示使用sni证书，false表示使用合用证书（暂不支持）"}
	UseForSni *string `json:"use-for-sni,omitempty" xml:"use-for-sni,omitempty"`
	// {"en":"Certificate ID, and it is the certificate ID returned by the system after the new certificate is successfully added.","zh_CN":"证书ID，新增证书成功后，系统返回的证书ID\nuse-ssl为true时，才能传ssl-certificate-id。（点播和下载加速类型的证书需要下单给运维单独配置）"}
	SslCertificateId *string `json:"ssl-certificate-id,omitempty" xml:"ssl-certificate-id,omitempty"`
}

type UpdateCdnDomainRequestCacheBehaviors struct {
	// {"en":"The url matching mode supports fuzzy regularization. The optional values are?: /(a|b)/*.(jpg|bmp|png|gif) and other regular contents. If you want to modify the caching rules, this item is required.","zh_CN":"url匹配模式，支持正则，如果是全部匹配，入参可以配置为：*\n如果要修改缓存规则，此项必填"}
	PathPattern *string `json:"path-pattern,omitempty" xml:"path-pattern,omitempty"`
	// {"en":"Indicates the priority of a configuration, the larger the value, the higher the priority.","zh_CN":"表示一条配置的优先级，值越大优先级越高"}
	Priority *string `json:"priority,omitempty" xml:"priority,omitempty"`
	// {"en":"Cache Time: Set the time corresponding to the cache object. Input Parameters format: integer, set to 0 if no cache is used. There is no upper limit on the cache time rule. The time is set attuned to the customer's own needs. If the customer feels that some of the files does not change frequently, then the setting is longer. For example, the text class js, css, html, etc. can be set shorter, the picture, video and audio classes can be set longer (because the cache time will be replaced by the new file due to the file heat algorithm, the suggestion is that the length should not exceed one month)\nIf you want to modify the caching rules, this item is required.","zh_CN":"缓存时间：设置缓存对象对应的时间。入参格式：整数，不缓存设置为0。\n缓存时间理论上没有上限限制，这个时间根据客户自身的需求设定，如果客户觉得其中一些文件，变更不频繁，那么就设置长一点。例如，文本类的js，css，html等可以设置得短一些，图片、视频音频类的可以设置的长一点（因为缓存时间会因文件热度算法，旧文件会被新文件替换掉，最长建议不要超过一个月）\n如果要修改缓存规则，此项必填"}
	CacheTtl *string `json:"cache-ttl,omitempty" xml:"cache-ttl,omitempty"`
	// {"en":"Cache Time unit: Set the time unit corresponding to the cache object: such as s, m, h, d. If no unit is entered, the default is seconds.","zh_CN":"缓存时间单位：设置缓存对象对应的时间单位：比如s、m、h、d。不输入单位默认是秒"}
	CacheUnit *string `json:"cache-unit,omitempty" xml:"cache-unit,omitempty"`
	// {"en":"Ignore that the source station does not cache the header. The optional values are true and false, which are used to ignore the two configurations of cache-control in the request header (private, no-cache) and the authorization is set by the client.","zh_CN":"忽略源站不缓存头。可选值为true和false，用于忽略请求头中cache-control的两种配置（private，no-cache）和客户端设置的Authorization。\nture表示会忽略掉源站对于这三者的设定。使得资源能够以cache-control: public的方式缓存在服务节点上，然后我们的节点才能缓存这种类型的资源，提供加速服务。\nfalse表示当源站对某种资源设定了cache-control: private,cache-control:no-cache或指定根据authorization进行缓存时，我们的服务节点将不会对此类文件进行缓存。"}
	IgnoreCacheControl *string `json:"ignore-cache-control,omitempty" xml:"ignore-cache-control,omitempty"`
}

type UpdateCdnDomainRequestPublishPoints struct {
	// {"en":"Livestream domain settings. Publish point, support multiple, do not pass the system by default to generate a publishing point uri for [/]","zh_CN":"发布点，支持多个，不传系统默认生成一条发布点uri为“/”"}
	Uri *string `json:"uri,omitempty" xml:"uri,omitempty"`
}

type UpdateCdnDomainRequestOriginConfigAdvOriginConfigs struct {
	// {"en":"The advanced origin monitoring url, and requests <master-ips> through the url. If the response is neither 2** nor 3** response, it is considered that the primary source ip is faulty, and <backup-ips> is used at this time.","zh_CN":"高级源监控url，通过该url请求<master-ips>，如果返回非2**，3**响应时，认为主要回源ip故障，此时使用<backup-ips>。 需要输入完整的url，例如：http://a.example.com/test.html"}
	DetectUrl *string `json:"detect-url,omitempty" xml:"detect-url,omitempty"`
	// {"en":"Advanced source monitoring period, and the unit is in seconds, optional as an integer greater than or equal to 0, 0 means no monitoring","zh_CN":"高级源监控周期，单位秒，可选值为大于等于0的整数，0表示不监控"}
	DetectPeriod *string `json:"detect-period,omitempty" xml:"detect-period,omitempty"`
	// {"en":"adv-origin-config","zh_CN":"高级源配置"}
	AdvOriginConfig []*UpdateCdnDomainRequestOriginConfigAdvOriginConfigsAdvOriginConfig `json:"adv-origin-config,omitempty" xml:"adv-origin-config,omitempty" type:"Repeated"`
}

type UpdateCdnDomainRequestOriginConfigAdvOriginConfigsAdvOriginConfig struct {
	// {"en":"The advanced source mainly returns the source IP. Multiple IPs are separated by a semicolon ';', and the returned source IP cannot be repeated.","zh_CN":"高级源主要回源IP，多个IP用分号&ldquo;;&rdquo;分隔，回源IP不能重复"}
	MasterIps *string `json:"master-ips,omitempty" xml:"master-ips,omitempty"`
	// {"en":"Advanced source backup source IP, multiple IPs are separated by semicolon ';', and the returned source IP cannot be duplicated.","zh_CN":"高级源备用回源IP，多个IP用分号&ldquo;;&rdquo;分隔，回源IP不能重复"}
	BackupIps *string `json:"backup-ips,omitempty" xml:"backup-ips,omitempty"`
}

type UpdateCdnDomainResponse struct {
	// {"en":"Error code occurs when HTTP Status is not 202, indicating the error type of the current request calls.","zh_CN":"Error code occurs when HTTPStatus is not 202, indicating the error type of the current request calls."}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"Response information, demonstrates success when it is successful.","zh_CN":"Response information, demonstrates success when it is successful."}
	Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}
type CertificateRequest struct {
	ZoneID      string `json:"zoneId,omitempty"` // cloudflare 必填参数
	ID          *int   `json:"id,omitempty"`
	Name        string `json:"name,omitempty" require:"true"`
	Certificate string `json:"certificate,omitempty" require:"true"`
	PrivateKey  string `json:"privateKey,omitempty"`
	CsrId       string `json:"csrId,omitempty"`
	Comment     string `json:"comment,omitempty"`
}

type QueryCertificateListResponse struct {
	// {"en":"Certificate list information","zh_CN":"证书列表信息"}
	SslCertificates []*QueryCertificateListResponseSslCertificates `json:"ssl-certificate,omitempty" xml:"ssl-certificate,omitempty" require:"true" type:"Repeated"`
}

type QueryCertificateListResponseSslCertificates struct {
	// {"en":"Certificate ID","zh_CN":"证书ID"}
	CertificateId *string `json:"certificate-id,omitempty" xml:"certificate-id,omitempty" require:"true"`
	// {"en":"Certificate name, unique to customer granularity","zh_CN":"证书名称，客户粒度下是唯一的"}
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// {"en":"Remarks on cerfiticate file","zh_CN":"证书文件的备注"}
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty" require:"true"`
	// {"en":"Shared, optional values are true and false, true represents shared certificates, false represents unshared certificates, default is false\nThis certificate allows cross-customer use when share-ssl is true. (The API does not support cross-customer use certificates. Contact customer service for manual configuration if required.)","zh_CN":"是否共享，true表示共享证书，false表示非共享证书"}
	ShareSsl *string `json:"share-ssl,omitempty" xml:"share-ssl,omitempty" require:"true"`
	// {"en":"Certificate validity start time (CST), such as 2016-08-01 07:00:00","zh_CN":"证书有效期的起始时间（CST时区），例如：2016-08-01 07:00:00"}
	CertificateValidityFrom *string `json:"certificate-validity-from,omitempty" xml:"certificate-validity-from,omitempty" require:"true"`
	// {"en":"Certificate validity end time (CST), such as 2018-08-01 19:00:00","zh_CN":"证书有效期的到期时间（CST时区），例如：2018-08-01 19:00:00"}
	CertificateValidityTo *string `json:"certificate-validity-to,omitempty" xml:"certificate-validity-to,omitempty" require:"true"`
	// {"en":"List of domain names using the current certificate","zh_CN":"使用当前证书的域名列表"}
	RelatedDomains []*QueryCertificateListResponseSslCertificatesRelatedDomains `json:"related-domains,omitempty" xml:"related-domains,omitempty" require:"true" type:"Repeated"`
	// {"en":"dns-names","zh_CN":"授权域名列表，证书使用者可选名称，父标签"}
	DnsNames []string `json:"dns-names,omitempty" xml:"dns-names,omitempty" require:"true" type:"Repeated"`
	// {"en":"The CRT certificate serial number","zh_CN":"crt证书序列号"}
	CertificateSerial *string `json:"certificate-serial,omitempty" xml:"certificate-serial,omitempty" require:"true"`
	// {"en":"The MD5 value of CRT file.","zh_CN":"CRT文件内容的md5值。"}
	CrtMd5 *string `json:"crt-md5,omitempty" xml:"crt-md5,omitempty" require:"true"`
	// {"en":"The MD5 value of KEY file.","zh_CN":"KEY文件内容的md5值。"}
	KeyMd5 *string `json:"key-md5,omitempty" xml:"key-md5,omitempty" require:"true"`
	// {"en":"The MD5 value of CA file.","zh_CN":"CA。"}
	CaMd5 *string `json:"ca-md5,omitempty" xml:"ca-md5,omitempty" require:"true"`
	// {"en":"The CRT certificate issuer","zh_CN":"crt证书颁布者"}
	CertificateIssuer *string `json:"certificate-issuer,omitempty" xml:"certificate-issuer,omitempty" require:"true"`
}

type QueryCertificateListResponseSslCertificatesRelatedDomains struct {
	// {"en":"Accelerated domain name ID","zh_CN":"加速域名ID"}
	DomainId *string `json:"domain-id,omitempty" xml:"domain-id,omitempty" require:"true"`
	// {"en":"Name of accelerated domain name","zh_CN":"加速域名的名称"}
	DomainName *string `json:"domain-name,omitempty" xml:"domain-name,omitempty" require:"true"`
}

type QueryCertificateListRequest struct{}

// ============================================================================
// Certificate Application 证书申请相关模型
// ============================================================================

// CreateCertificateApplicationOrderRequest 创建证书申请订单请求
type CreateCertificateApplicationOrderRequest struct {
	// 证书名称，最长不超过 128 个字符
	CertificateName *string `json:"certificateName,omitempty" xml:"certificateName,omitempty"`
	// 证书描述，最长不超过 256 个字符
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 是否自动续签：true,false
	AutoRenew *string `json:"autoRenew,omitempty" xml:"autoRenew,omitempty"`
	// 证书品牌：LE,TrustAsia,GlobalSign
	CertificateBrand *string `json:"certificateBrand,omitempty" xml:"certificateBrand,omitempty" require:"true"`
	// 证书规格
	CertificateSpec *string `json:"certificateSpec,omitempty" xml:"certificateSpec,omitempty" require:"true"`
	// 证书类型：DV,OV
	CertificateType *string `json:"certificateType,omitempty" xml:"certificateType,omitempty" require:"true"`
	// 证书算法：RSA2048,ECDSA256
	Algorithm *string `json:"algorithm,omitempty" xml:"algorithm,omitempty" require:"true"`
	// 是否自动验证：true,false
	AutoValidate *string `json:"autoValidate,omitempty" xml:"autoValidate,omitempty" require:"true"`
	// 验证方式：HTTP,DNS
	ValidateMethod *string `json:"validateMethod,omitempty" xml:"validateMethod,omitempty" require:"true"`
	// 是否自动部署：true,false
	AutoDeploy *string `json:"autoDeploy,omitempty" xml:"autoDeploy,omitempty" require:"true"`
	// 证书有效天数
	ValidityDays *int `json:"validityDays,omitempty" xml:"validityDays,omitempty" require:"true"`
	// 证书签名请求信息
	IdentificationInfo *CreateCertificateApplicationOrderRequestIdentificationInfo `json:"identificationInfo,omitempty" xml:"identificationInfo,omitempty" require:"true" type:"Struct"`
	// 备用证书品牌
	BackupCertificateBrand *string `json:"backupCertificateBrand,omitempty" xml:"backupCertificateBrand,omitempty"`
	// 组织验证方式：default,self_validate,none
	OrgValidateMethod *string `json:"orgValidateMethod,omitempty" xml:"orgValidateMethod,omitempty"`
	// 域名类型：single,multi
	DomainType *string `json:"domainType,omitempty" xml:"domainType,omitempty"`
	// 是否批量申请：true,false
	BatchApply *string `json:"batchApply,omitempty" xml:"batchApply,omitempty"`
	// 订单管理联系人
	Admin *CreateCertificateApplicationOrderRequestAdmin `json:"admin,omitempty" xml:"admin,omitempty" type:"Struct"`
	// 技术联系人
	Tech *CreateCertificateApplicationOrderRequestTech `json:"tech,omitempty" xml:"tech,omitempty" type:"Struct"`
	// DNS 托管商信息
	DnsProviderInfos []*CreateCertificateApplicationOrderRequestDnsProviderInfos `json:"dnsProviderInfos,omitempty" xml:"dnsProviderInfos,omitempty" type:"Repeated"`
}

// CreateCertificateApplicationOrderRequestIdentificationInfo 证书签名请求信息
type CreateCertificateApplicationOrderRequestIdentificationInfo struct {
	// 国家，2 个字符的 ISO-3166 国家代码
	Country *string `json:"country,omitempty" xml:"country,omitempty"`
	// 省
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// 城市
	City *string `json:"city,omitempty" xml:"city,omitempty"`
	// 公司
	Company *string `json:"company,omitempty" xml:"company,omitempty"`
	// 部门
	Department *string `json:"department,omitempty" xml:"department,omitempty"`
	// 证书的通用名称（必填）
	CommonName *string `json:"commonName,omitempty" xml:"commonName,omitempty" require:"true"`
	// 邮箱
	Email *string `json:"email,omitempty" xml:"email,omitempty"`
	// 街道
	Street *string `json:"street,omitempty" xml:"street,omitempty"`
	// 证书将提供服务的域名列表（必填）
	SubjectAlternativeNames []*string `json:"subjectAlternativeNames,omitempty" xml:"subjectAlternativeNames,omitempty" require:"true" type:"Repeated"`
	// 街道 1
	Street1 *string `json:"street1,omitempty" xml:"street1,omitempty"`
	// 联系电话
	Phone *string `json:"phone,omitempty" xml:"phone,omitempty"`
	// 邮政编码
	PostalCode *string `json:"postalCode,omitempty" xml:"postalCode,omitempty"`
}

// CreateCertificateApplicationOrderRequestAdmin 订单管理联系人
type CreateCertificateApplicationOrderRequestAdmin struct {
	// 名
	FirstName *string `json:"firstName,omitempty" xml:"firstName,omitempty"`
	// 姓
	LastName *string `json:"lastName,omitempty" xml:"lastName,omitempty"`
	// 电话
	Phone *string `json:"phone,omitempty" xml:"phone,omitempty"`
	// 邮箱
	Email *string `json:"email,omitempty" xml:"email,omitempty"`
	// 职位
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
}

// CreateCertificateApplicationOrderRequestTech 技术联系人
type CreateCertificateApplicationOrderRequestTech struct {
	// 名
	FirstName *string `json:"firstName,omitempty" xml:"firstName,omitempty"`
	// 姓
	LastName *string `json:"lastName,omitempty" xml:"lastName,omitempty"`
	// 电话
	Phone *string `json:"phone,omitempty" xml:"phone,omitempty"`
	// 邮箱
	Email *string `json:"email,omitempty" xml:"email,omitempty"`
	// 职位
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
}

// CreateCertificateApplicationOrderRequestDnsProviderInfos DNS 托管商信息
type CreateCertificateApplicationOrderRequestDnsProviderInfos struct {
	// 域名（必填）
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
	// DNS 托管商编码：CloudDNS,CloudFlare,DNSPod.cn 等
	DnsProviderCode *string `json:"dnsProviderCode,omitempty" xml:"dnsProviderCode,omitempty"`
	// DNS API 凭证，JSON 格式
	DnsApiAccess *string `json:"dnsApiAccess,omitempty" xml:"dnsApiAccess,omitempty"`
	// 是否使用别名验证：true,false
	EnableDnsAliasMode *string `json:"enableDnsAliasMode,omitempty" xml:"enableDnsAliasMode,omitempty"`
	// 验证别名
	ValidateAliasDomain *string `json:"validateAliasDomain,omitempty" xml:"validateAliasDomain,omitempty"`
}

// CreateCertificateApplicationOrderResponse 创建证书申请订单响应
type CreateCertificateApplicationOrderResponse struct {
	// 响应码，成功为 0
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// 响应信息
	Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
	// 响应数据
	Data *CreateCertificateApplicationOrderResponseData `json:"data,omitempty" xml:"data,omitempty" require:"true" type:"Struct"`
}

// CreateCertificateApplicationOrderResponseData 响应数据
type CreateCertificateApplicationOrderResponseData struct {
	// 订单 ID
	OrderId *string `json:"orderId,omitempty" xml:"orderId,omitempty" require:"true"`
	// 订单 ID 列表
	OrderIds []*string `json:"orderIds,omitempty" xml:"orderIds,omitempty" require:"true" type:"Repeated"`
	// 采购记录 ID 列表
	PurchaseRecordIds []*string `json:"purchaseRecordIds,omitempty" xml:"purchaseRecordIds,omitempty" require:"true" type:"Repeated"`
	// 验证别名列表
	ValidateAliasDomains []*CreateCertificateApplicationOrderResponseDataValidateAliasDomains `json:"validateAliasDomains,omitempty" xml:"validateAliasDomains,omitempty" require:"true" type:"Repeated"`
	// 域名与订单关联关系
	DomainOrderRelationInfos []*CreateCertificateApplicationOrderResponseDataDomainOrderRelationInfos `json:"domainOrderRelationInfos,omitempty" xml:"domainOrderRelationInfos,omitempty" require:"true" type:"Repeated"`
}

// CreateCertificateApplicationOrderResponseDataValidateAliasDomains 验证别名
type CreateCertificateApplicationOrderResponseDataValidateAliasDomains struct {
	// 域名
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
	// 验证别名
	ValidateAliasDomain *string `json:"validateAliasDomain,omitempty" xml:"validateAliasDomain,omitempty" require:"true"`
}

// CreateCertificateApplicationOrderResponseDataDomainOrderRelationInfos 域名与订单关联关系
type CreateCertificateApplicationOrderResponseDataDomainOrderRelationInfos struct {
	// 域名名称
	DomainName *string `json:"domainName,omitempty" xml:"domainName,omitempty" require:"true"`
	// 订单 ID
	SalesOrderId *string `json:"salesOrderId,omitempty" xml:"salesOrderId,omitempty" require:"true"`
	// 采购记录 ID
	PurchaseRecordId *string `json:"purchaseRecordId,omitempty" xml:"purchaseRecordId,omitempty" require:"true"`
}

// ============================================================================
// Upload Certificate 上传证书相关模型 (API: POST /api/certificate)
// ============================================================================

// CreateCertificateV2Request 上传证书请求（手动上传已签发的证书）
type CreateCertificateV2Request struct {
	// 证书名称（必填）
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 证书内容，PEM 格式，包含 CRT 文件、CA 文件（必填）
	Certificate *string `json:"certificate,omitempty" xml:"certificate,omitempty" require:"true"`
	// 证书私钥，PEM 格式。当指定 csrId 时不需要
	PrivateKey *string `json:"privateKey,omitempty" xml:"privateKey,omitempty"`
	// CSR ID，证书申请文件的 id（创建 CSR 时返回的 ID）。指定 csrId 时不需要 privatekey
	CsrId *int `json:"csrId,omitempty" xml:"csrId,omitempty"`
	// 备注
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
}

// CreateCertificateV2Response 上传证书响应
type CreateCertificateV2Response struct {
	// 状态码
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// 响应信息
	Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}
