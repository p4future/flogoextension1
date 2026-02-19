package  SetAndLog

import "github.com/project-flogo/core/data/coerce"

type Settings struct {

}

type Input struct {
	
	
    Input1 string `md:"Input1,required"`
	
}

type Output struct {

}


func (i *Input) FromMap(values map[string]interface{}) error {
	var err error


	// Input1 string 
	
	i. Input1, err = coerce.ToString(values["Input1"])
	
	if err != nil {
		return err
	}

	return nil
}

func (i *Input) ToMap() map[string]interface{} {

	return map[string]interface{}{

		"Input1": i.Input1,
	}

}


func (o *Output) FromMap(values map[string]interface{}) error {
	var err error



	return nil
}

func (o *Output) ToMap() map[string]interface{} {

	return map[string]interface{}{
		
	}

}
