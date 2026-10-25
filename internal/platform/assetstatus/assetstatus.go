package assetstatus

import dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"

var vn = map[dbgen.AssetsStatus]string{
	dbgen.AssetsStatusINSTOCK:            "Trong kho",
	dbgen.AssetsStatusINUSE:              "Đang sử dụng",
	dbgen.AssetsStatusMAINTENANCE:        "Đang bảo trì",
	dbgen.AssetsStatusBROKEN:             "Hỏng",
	dbgen.AssetsStatusPENDINGLIQUIDATION: "Chờ thanh lý",
	dbgen.AssetsStatusLIQUIDATED:         "Đã thanh lý",
}

func VN(s dbgen.AssetsStatus) string {
	if v, ok := vn[s]; ok {
		return v
	}
	return string(s)
}
