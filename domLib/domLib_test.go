// test domLib
package domLib

import (
	"fmt"
	"testing"
)


func TestReadDomains(t *testing.T) {

	yamlFilnam := "testDomains.yaml"
	domList, err := ReadDomains(yamlFilnam)
	if err != nil {t.Errorf("ReadDomains failed: %v\n", err)}
	if len(domList) == 0 {t.Errorf("no domList from ReadDomains\n")}
}

func TestListDomains(t *testing.T) {

	domList, err :=	ListDomains()
	if err != nil {t.Errorf("error -- ListDomains: %v\n", err)}
	if len(domList) == 0 {t.Errorf("error -- domList content fail!\n")}

//	fmt.Printf("*** domains %d ***\n",len(domList))
	PrintDomList(domList)
}

func TestGenYamlDirList(t *testing.T) {

	testFil := "testDomains.yaml"
	err := GenYamlDirList(testFil)
	if err != nil {t.Errorf("error -- GenYamlDirList: %v\n", err)}

	domList, err := ReadDomains(testFil)
	if err != nil {t.Errorf("error -- ReadDomains: %v\n", err)}
	if len(domList) == 0 {t.Errorf("error -- domList content fail!\n")}

}

func TestCheckCloud(t *testing.T) {

    err := CheckCloud()
    if err != nil {t.Errorf("error -- CheckCloud: %v\n", err)}
}

func TestCheckDomain(t *testing.T) {

    err := CheckDomain("ntest.imgerp.eu")
    if err != nil {t.Errorf("error -- CheckDomain: %v\n", err)}
}

func TestCheckDomainExt(t *testing.T) {

    _, err := CheckDomainExt("ntest.imgerp.eu")
    if err != nil {t.Errorf("error -- CheckDomainExt:\n%v\n", err)}

    _, err = CheckDomainExt("gamma.imgerp.eu")
    if err != nil {t.Errorf("error -- CheckDomainExt gamma:\n%v\n", err)}

    errList, err := CheckDomainExt("delta.imgerp.eu")
    if err != nil {
		t.Errorf("error -- CheckDomainExt delta:\n%v\n", err)
		for i:=0; i<len(errList); i++ {
			fmt.Printf(" err[%d]: %s",i+1, errList[i])
		}
	}

//	func ListError(err []error) {


//	}
}


func TestDelDomain(t *testing.T) {

	err := DelDomain("ntest.imgerp.eu")
    if err != nil {t.Errorf("error -- DelDomain: %v\n", err); return;}

}

func TestAddDomain(t *testing.T) {

    err := AddDomain("ntest.imgerp.eu")
    if err != nil {t.Errorf("error -- AddDomain: %v\n", err); return;}

    err = CheckDomain("ntest.imgerp.eu")
    if err != nil {t.Errorf("error -- CheckDomain: %v\n", err)}

}

func TestCreCr(t *testing.T) {

	err := CreCr("ntest.imgerp.eu")
    if err != nil {t.Errorf("error -- CreCr: %v\n", err); return;}

	err = CreLink("ntest.imgerp.eu")
    if err != nil {t.Errorf("error -- CreLink: %v\n", err)}

}

func TestGetTlsCert(t *testing.T) {

//	cert, err := GetTlsCert("alpha.imgerp.eu")
	_, err := GetTlsCert("alpha.imgerp.eu")
    if err != nil {t.Errorf("error -- TestGetTlsCert: %v\n", err); return;}

}

func TestGetDomain (t *testing.T) {

	domStr := "alpha.imgerp.eu, beta.imgerp.eu"
	yamlStr := ""
	domList, err := GetDomainList(domStr, yamlStr)
	if err != nil {t.Errorf("error -- TestGetDomain: %v\n", err); return;}

	if len(domList) == 0 {t.Errorf("error -- TestGetDomain no domain list!\n")}
	if len(domList) != 2 {t.Errorf("error -- TestGetDomain incorrect list!\n")}
}
