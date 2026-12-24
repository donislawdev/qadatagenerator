package requests

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/request"
)

// jmeterFile is a test plan of JMeter, and jmeterList the requests it sends, one
// to a line.
//
// # Why the requests are not in the plan
//
// JMeter keeps a plan in memory whole, and reads a list a line at a time.
const (
	jmeterFile = "requests.jmx"
	jmeterList = "requests.jmeter.tsv"
)

type jmeter struct {
	kit
	list *file
}

func openJMeter(of kit) (writer, error) {
	plan, err := create(of.files, jmeterFile)
	if err != nil {
		return nil, err
	}
	made := &jmeter{kit: of}
	if err := plan.put(made.plan()); err != nil {
		return nil, err
	}
	if err := plan.close(); err != nil {
		return nil, err
	}
	made.list, err = create(of.files, jmeterList)
	return made, err
}

// add writes one line of the list. Nothing in it holds a tab or a line end: a name
// has them written out, and so has JSON. The last column is there because JMeter
// drops the empty ones at the end of a line, and a body can be empty.
func (j *jmeter) add(made request.Request) error {
	return j.list.put(made.Name(), "\t", j.variables[made.Records[0].Entity], "\t", made.Type, "\t",
		j.passes(made), "\t", string(made.Body), "\t.\n")
}

// passes is the statuses a request passes with.
func (j *jmeter) passes(made request.Request) string {
	accept, reject := j.Statuses.Accept, j.Statuses.Reject
	switch made.Want() {
	case request.Refused:
		return pattern(reject)
	case request.Either:
		return pattern(accept, reject)
	case request.Taken:
	}
	if made.Original {
		return orThere(pattern(accept))
	}
	return pattern(accept)
}

func (j *jmeter) end() error { return j.list.close() }

func (j *jmeter) plan() string {
	var addresses strings.Builder
	for _, address := range j.To {
		name := j.variables[address.Entity]
		addresses.WriteString("          <elementProp name=\"" + name + "\" elementType=\"Argument\">\n" +
			"            <stringProp name=\"Argument.name\">" + name + "</stringProp>\n" +
			"            <stringProp name=\"Argument.value\">" + inXML(address.URL) + "</stringProp>\n" +
			"            <stringProp name=\"Argument.metadata\">=</stringProp>\n" +
			"          </elementProp>\n")
	}
	token, aboutToken := "", ""
	if j.Bearer {
		token = strings.ReplaceAll(jmeterToken, "@TOKEN@", TokenVariable)
		aboutToken = "\n     The token is read from the environment variable " + TokenVariable + "."
	}
	return strings.NewReplacer("@TITLE@", inXML(unevaluated(j.title)), "@ADDRESSES@", addresses.String(), "@LIST@", jmeterList,
		"@METHOD@", j.Method, "@AUTHORIZATION@", token, "@ABOUT@", aboutToken,
		// Two hyphens end a comment, and the command has none.
		"@RUN@", j.command()).Replace(jmeterPlan)
}

// unevaluated parts the two characters JMeter takes for the start of a function.
//
// JMeter carries out a function wherever one stands in a plan, and one of them
// runs any code it is given. The title is the only text of a recipe that stands
// in the plan itself. Everything else is read from the list, and what comes from
// there is not looked at again.
func unevaluated(title string) string { return strings.ReplaceAll(title, "${", "$ {") }

// jmeterToken is the header with the token, read when the plan runs.
const jmeterToken = `              <elementProp name="" elementType="Header">
                <stringProp name="Header.name">Authorization</stringProp>
                <stringProp name="Header.value">Bearer ${__groovy(System.getenv('@TOKEN@'))}</stringProp>
              </elementProp>
`

// jmeterPlan is one thread that reads the list to its end and sends each line.
// Asserion is how JMeter itself spells that property.
const jmeterPlan = `<?xml version="1.0" encoding="UTF-8"?>
<!-- Written by QA Data Generator.
     Send the requests in the folder this file is in, with
       @RUN@
     and compare the file with the answers with the manifest.@ABOUT@ -->
<jmeterTestPlan version="1.2" properties="5.0" jmeter="5.6.3">
  <hashTree>
    <TestPlan guiclass="TestPlanGui" testclass="TestPlan" testname="@TITLE@">
      <elementProp name="TestPlan.user_defined_variables" elementType="Arguments" guiclass="ArgumentsPanel" testclass="Arguments">
        <collectionProp name="Arguments.arguments">
@ADDRESSES@        </collectionProp>
      </elementProp>
    </TestPlan>
    <hashTree>
      <ThreadGroup guiclass="ThreadGroupGui" testclass="ThreadGroup" testname="requests">
        <intProp name="ThreadGroup.num_threads">1</intProp>
        <intProp name="ThreadGroup.ramp_time">0</intProp>
        <stringProp name="ThreadGroup.on_sample_error">continue</stringProp>
        <elementProp name="ThreadGroup.main_controller" elementType="LoopController" guiclass="LoopControlPanel" testclass="LoopController">
          <stringProp name="LoopController.loops">-1</stringProp>
          <boolProp name="LoopController.continue_forever">false</boolProp>
        </elementProp>
      </ThreadGroup>
      <hashTree>
        <CSVDataSet guiclass="TestBeanGUI" testclass="CSVDataSet" testname="the list of requests">
          <stringProp name="filename">@LIST@</stringProp>
          <stringProp name="fileEncoding">UTF-8</stringProp>
          <stringProp name="variableNames">label,to,type,expect,body,end</stringProp>
          <boolProp name="ignoreFirstLine">false</boolProp>
          <stringProp name="delimiter">\t</stringProp>
          <boolProp name="quotedData">false</boolProp>
          <boolProp name="recycle">false</boolProp>
          <boolProp name="stopThread">true</boolProp>
          <stringProp name="shareMode">shareMode.all</stringProp>
        </CSVDataSet>
        <hashTree/>
        <HTTPSamplerProxy guiclass="HttpTestSampleGui" testclass="HTTPSamplerProxy" testname="${label}">
          <stringProp name="HTTPSampler.path">${__V(${to})}</stringProp>
          <stringProp name="HTTPSampler.method">@METHOD@</stringProp>
          <stringProp name="HTTPSampler.contentEncoding">UTF-8</stringProp>
          <boolProp name="HTTPSampler.follow_redirects">false</boolProp>
          <boolProp name="HTTPSampler.auto_redirects">false</boolProp>
          <boolProp name="HTTPSampler.use_keepalive">true</boolProp>
          <boolProp name="HTTPSampler.postBodyRaw">true</boolProp>
          <elementProp name="HTTPsampler.Arguments" elementType="Arguments">
            <collectionProp name="Arguments.arguments">
              <elementProp name="" elementType="HTTPArgument">
                <boolProp name="HTTPArgument.always_encode">false</boolProp>
                <stringProp name="Argument.value">${body}</stringProp>
                <stringProp name="Argument.metadata">=</stringProp>
              </elementProp>
            </collectionProp>
          </elementProp>
        </HTTPSamplerProxy>
        <hashTree>
          <HeaderManager guiclass="HeaderPanel" testclass="HeaderManager" testname="headers">
            <collectionProp name="HeaderManager.headers">
              <elementProp name="" elementType="Header">
                <stringProp name="Header.name">Content-Type</stringProp>
                <stringProp name="Header.value">${type}</stringProp>
              </elementProp>
@AUTHORIZATION@            </collectionProp>
          </HeaderManager>
          <hashTree/>
          <ResponseAssertion guiclass="AssertionGui" testclass="ResponseAssertion" testname="the answer is the expected one">
            <collectionProp name="Asserion.test_strings">
              <stringProp name="0">${expect}</stringProp>
            </collectionProp>
            <stringProp name="Assertion.test_field">Assertion.response_code</stringProp>
            <boolProp name="Assertion.assume_success">true</boolProp>
            <intProp name="Assertion.test_type">1</intProp>
          </ResponseAssertion>
          <hashTree/>
        </hashTree>
      </hashTree>
    </hashTree>
  </hashTree>
</jmeterTestPlan>
`
