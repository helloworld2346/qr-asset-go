package print  
  
import (  
	"encoding/json"  
	"net/http"  
  
	"github.com/go-chi/chi/v5"  
  
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"  
)  
  
type Handler struct{ svc *Service }  
  
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }  
  
func (h *Handler) Register(r chi.Router) {  
	r.Post("/print/labels", h.labels)  
}  
  
type labelsRequest struct {  
	IDs         []string `json:"ids"`  
	LabelPreset string   `json:"label_preset"`  
	Copies      int      `json:"copies"`  
}  
  
func (h *Handler) labels(w http.ResponseWriter, r *http.Request) {  
	c := httpkit.ClaimsFrom(r.Context())  
	if c == nil {  
		httpkit.Error(w, httpkit.ErrUnauthorized)  
		return  
	}  
	var in labelsRequest  
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {  
		httpkit.Error(w, httpkit.ErrBadRequest.With("BAD_JSON", "invalid JSON body"))  
		return  
	}  
	if len(in.IDs) == 0 {  
		httpkit.Error(w, httpkit.ErrBadRequest.With("NO_IDS", "ids is required"))  
		return  
	}  
  
	pdf, err := h.svc.Labels(r.Context(), *c, in.IDs, in.LabelPreset, in.Copies)  
	if err != nil {  
		httpkit.Error(w, err)  
		return  
	}  
	w.Header().Set("Content-Type", "application/pdf")  
	w.Header().Set("Content-Disposition", `inline; filename="labels.pdf"`)  
	_, _ = w.Write(pdf)  
}