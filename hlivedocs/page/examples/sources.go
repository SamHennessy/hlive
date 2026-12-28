package examples

import _ "embed"

//go:embed animation_demo.go
var animationSource string

//go:embed sortable_list_demo.go
var sortableListSource string

//go:embed background_work_demo.go
var backgroundWorkSource string

//go:embed diff_apply_demo.go
var callbackSource string

//go:embed click_demo.go
var clickSource string

//go:embed clock_demo.go
var clockSource string

//go:embed file_upload_demo.go
var fileUploadSource string

//go:embed hover_demo.go
var hoverSource string

//go:embed initial_sync_demo.go
var initialSyncSource string

//go:embed local_render_demo.go
var localRenderSource string

//go:embed preempt_demo.go
var preemptSource string

//go:embed pubsub_demo.go
var pubsubSource string

//go:embed session_demo.go
var sessionSource string

//go:embed todo_demo.go
var todoSource string

//go:embed url_params_demo.go
var urlParamsSource string
