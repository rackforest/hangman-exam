package ui

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/suite"
)

type MessagesTestSuite struct {
	suite.Suite
}

func TestMessages(t *testing.T) {
	suite.Run(t, &MessagesTestSuite{})
}

func (s *MessagesTestSuite) TestLoadMessages() {
	s.Run("all en messages are loaded", func() {
		m, err := LoadMessages("testdata/en.json")
		s.NoError(err)
		v := reflect.ValueOf(*m)
		for i := 0; i < v.NumField(); i++ {
			fieldValue := v.Field(i)
			s.NotEmpty(fieldValue.String())
		}
	})

	s.Run("missing file", func() {
		m, err := LoadMessages("qq")
		s.ErrorContains(err, "could not open language file")
		s.Nil(m)
	})

	s.Run("invalid file", func() {
		m, err := LoadMessages("testdata/invalid_en.json")
		s.ErrorContains(err, "could not parse language file")
		s.Nil(m)
	})

}
