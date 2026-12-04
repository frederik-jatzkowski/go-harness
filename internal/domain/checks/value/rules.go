package checksvalue

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/any/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/enums/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/app/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/dto/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/mapping/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/entityrule/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/repositoryrule/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/service/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/signature/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/slicereadme/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/typecount/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/valuerule/value"
)

type Rules struct {
	Enums       enumsvalue.Config
	TypeCount   typecountvalue.Config
	SliceReadme slicereadmevalue.Config
	Service     servicevalue.Config
	Signature   signaturevalue.Config
	Entity      entityrulevalue.Config
	Value       valuerulevalue.Config
	Repository  repositoryrulevalue.Config
	App         appvalue.Config
	DTO         dtovalue.Config
	Mapping     mappingvalue.Config
	Any         anyvalue.Config
}
