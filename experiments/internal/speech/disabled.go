//go:build !espeak

package speech

import "errors"

func Say([]int16, string, string, int, int) (int, error) {
	return 0, errors.New("the synthetic conversation needs libespeak-ng and the espeak build tag")
}
