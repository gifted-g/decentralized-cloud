
package storage

import "io/ioutil"

func SaveChunk(filename string, data []byte) error {
    return ioutil.WriteFile(filename, data, 0644)
}
