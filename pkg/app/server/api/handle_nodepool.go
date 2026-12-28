package api

import (
	"errors"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/cylonchau/kube-res-foresight/pkg/apis"
	"github.com/cylonchau/kube-res-foresight/pkg/app/query"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// NodePoolRouter serves the node pools: the groups of nodes a workload can be steered to, with their type, the Node Selector and the labels of their nodes.
type NodePoolRouter struct {
	DAO *rdb.NodePoolDAO
	// Modules and Service answer which pool each module is recommended.
	Modules *rdb.ModuleDAO
	Service *forecastsvc.Service
}

// Recommendations serves GET /node-pools/recommendations: every module (narrowed by a keyword: name, namespace or workload) with its resource class and the node pool recommended
// for it, worked out now.
// @Summary Node pool recommended for each module
// @Tags NodePool
// @Router /api/v1/node-pools/recommendations [get]
func (r *NodePoolRouter) Recommendations(c *gin.Context) {
	all, err := r.Modules.ListAll(c.Request.Context())
	if err != nil {
		query.InternalError(c, err)
		return
	}
	keyword := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	var inCluster map[uint]bool
	if cluster := strings.TrimSpace(c.Query("cluster")); cluster != "" {
		inCluster, err = r.Modules.IDsInCluster(c.Request.Context(), cluster)
		if err != nil {
			query.InternalError(c, err)
			return
		}
	}
	modules := make([]*model.ForecastModule, 0, len(all))
	for _, m := range all {
		if inCluster != nil && !inCluster[m.ID] {
			continue
		}
		if keyword == "" || strings.Contains(strings.ToLower(m.Name+"\n"+m.Namespace+"\n"+m.Workload), keyword) {
			modules = append(modules, m)
		}
	}
	sort.SliceStable(modules, func(i, j int) bool { return modules[i].Name < modules[j].Name })
	page, size := pageParams(c)
	shown, total := paginate(modules, page, size)
	rows, err := r.Service.ModulePools(c.Request.Context(), shown)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, gin.H{"list": rows, "total": total, "page": page, "pageSize": size})
}

// NodePoolReq is a pool as it is written: a create gives every field, an update only the ones it changes.
type NodePoolReq struct {
	Name         *string           `json:"name"`
	Kind         *string           `json:"kind"`
	NodeSelector map[string]string `json:"node_selector"`
	NodeLabels   map[string]string `json:"node_labels"`
	Enabled      *bool             `json:"enabled"`
}

func applyNodePool(p *model.NodePool, req *NodePoolReq) {
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Kind != nil {
		p.Kind = *req.Kind
	}
	if req.NodeSelector != nil {
		p.NodeSelector = req.NodeSelector
	}
	if req.NodeLabels != nil {
		p.NodeLabels = req.NodeLabels
	}
	if req.Enabled != nil {
		p.Enabled = *req.Enabled
	}
}

func (r *NodePoolRouter) writeError(c *gin.Context, err error) {
	if errors.Is(err, rdb.ErrNameTaken) {
		query.BadRequest(c, errors.New("a node pool of that name already exists"))
		return
	}
	query.HandleDBError(c, err)
}

// List serves GET /node-pools.
func (r *NodePoolRouter) List(c *gin.Context) {
	var opts apis.ListOptions
	if err := c.ShouldBindQuery(&opts); err != nil {
		query.BadRequest(c, err)
		return
	}
	list, total, err := r.DAO.List(c.Request.Context(), rdb.NodePoolFilter{Keyword: strings.TrimSpace(opts.Keyword), Kind: c.Query("kind"),
		Enabled: boolQuery(c, "enabled"), Page: int(opts.Page), Size: int(opts.PageSize)})
	if err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, gin.H{"list": list, "total": total, "page": opts.Page, "pageSize": opts.PageSize})
}

// Get serves GET /node-pools/:id.
func (r *NodePoolRouter) Get(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	p, err := r.DAO.Get(c.Request.Context(), id)
	if err != nil {
		query.HandleDBError(c, err)
		return
	}
	query.SuccessResponse(c, nil, p)
}

// Create serves POST /node-pools.
func (r *NodePoolRouter) Create(c *gin.Context) {
	var req NodePoolReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	p := &model.NodePool{Enabled: true}
	applyNodePool(p, &req)
	if err := p.Validate(); err != nil {
		query.BadRequest(c, err)
		return
	}
	if err := r.DAO.Create(c.Request.Context(), p); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, p)
}

// Update serves PUT /node-pools/:id.
func (r *NodePoolRouter) Update(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req NodePoolReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	p, err := r.DAO.Get(c.Request.Context(), id)
	if err != nil {
		query.HandleDBError(c, err)
		return
	}
	applyNodePool(p, &req)
	if err := p.Validate(); err != nil {
		query.BadRequest(c, err)
		return
	}
	if err := r.DAO.Update(c.Request.Context(), p); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, p)
}

// Delete serves DELETE /node-pools/:id.
func (r *NodePoolRouter) Delete(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := r.DAO.Delete(c.Request.Context(), []uint{id}); err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, "ok")
}

// BatchDelete serves POST /node-pools/batch-delete.
func (r *NodePoolRouter) BatchDelete(c *gin.Context) {
	var req apis.QueryByIDs
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	ids := make([]uint, 0, len(req.IDs))
	for _, id := range req.IDs {
		ids = append(ids, uint(id))
	}
	if err := r.DAO.Delete(c.Request.Context(), ids); err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, "ok")
}
