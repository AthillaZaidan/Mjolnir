package caching

import (
	"encoding/gob"
	"fmt"
	"os"

	algeo "mjolnir-backend/math"

	"gonum.org/v1/gonum/mat"
)

type denseData struct {
	Rows int
	Cols int
	Data []float64
}

type pcaCache struct {
	Mean []float64
	Uk denseData
	Zk []float64
	K int
	D int
	ImageVecs [][]float64
	ImageIDs  []string
}

type lsaCache struct {
	SVD svdCache
	DocRep denseData
	DocNorm denseData
	DocIDs []string
	IdfWeights []float64
	K int
	Vocab map[string]int
	VocabList []string
}

type svdCache struct {
	U denseData
	Z []float64
	Vt denseData
}

func Save(dir string, pca *algeo.PCAModel, lsa *algeo.LSAModel) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	if err := writeGob(dir+"/"+"pca.gob", toPCACache(pca)); err != nil {
		return fmt.Errorf("Error: %w", err)
	}

	if err := writeGob(dir+"/"+"lsa.gob", toLSACache(lsa)); err != nil {
		return fmt.Errorf("Error: %w", err)
	}

	return nil
}

func Load(dir string) (*algeo.PCAModel, *algeo.LSAModel, error) {
	var pcaCache pcaCache
	var lsaCache lsaCache
	if err := readGob(dir+"/"+"pca.gob", &pcaCache); err != nil {
		return nil, nil, err
	}
	if err := readGob(dir+"/"+"lsa.gob", &lsaCache); err != nil {
		return nil, nil, err
	}

	pca, _ := pcaCache.toPCAModel()
	lsa, _ := lsaCache.toLSAModel()

	return pca, lsa, nil
}

func Exists(dir string) (bool, error) {
	pcaPath := dir+"/"+"pca.gob"
	lsaPath := dir+"/"+"lsa.gob"

	if _, err := os.Stat(pcaPath); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	if _, err := os.Stat(lsaPath); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func toPCACache(model *algeo.PCAModel) pcaCache {
	c := pcaCache{
		Mean: append([]float64(nil), model.Mean...),
		Zk: append([]float64(nil), model.Zk...),
		K: model.K,
		D: model.D,
		ImageVecs: make([][]float64, len(model.ImageVecs)),
		ImageIDs: append([]string(nil), model.ImageIDs...),
	}

	c.Uk = newDenseData(model.Uk)

	for i, vec := range model.ImageVecs {
		c.ImageVecs[i] = append([]float64(nil), vec...)
	}

	return c
}

func (c pcaCache) toPCAModel() (*algeo.PCAModel, error) {
	uk, _ := c.Uk.toDense()

	model := &algeo.PCAModel{
		Mean: c.Mean,
		Uk: uk,
		Zk: c.Zk,
		K: c.K,
		D: c.D,
		ImageVecs: make([][]float64, len(c.ImageVecs)),
		ImageIDs: c.ImageIDs,
	}

	for i, vec := range c.ImageVecs {
		model.ImageVecs[i] = append([]float64(nil), vec...)
	}

	return model, nil
}

func toLSACache(model *algeo.LSAModel) lsaCache {
	vocabCopy := make(map[string]int, len(model.Vocab))
	for key, idx := range model.Vocab {
		vocabCopy[key] = idx
	}

	return lsaCache{
		SVD: svdCache{
			U: newDenseData(model.SVD.U),
			Z: append([]float64(nil), model.SVD.Z...),
			Vt: newDenseData(model.SVD.Vt),
		},
		DocRep: newDenseData(model.DocRep),
		DocNorm: newDenseData(model.DocNorm),
		DocIDs: append([]string(nil), model.DocIDs...),
		IdfWeights: append([]float64(nil), model.IdfWeights...),
		K: model.K,
		Vocab: vocabCopy,
		VocabList: append([]string(nil), model.VocabList...),
	}
}

func (c lsaCache) toLSAModel() (*algeo.LSAModel, error) {
	u, _ := c.SVD.U.toDense()
	vt, _ := c.SVD.Vt.toDense()
	docRep, _ := c.DocRep.toDense()
	docNorm, _ := c.DocNorm.toDense()

	return &algeo.LSAModel{
		SVD: &algeo.SVDResult{
			U: u,
			Z: c.SVD.Z,
			Vt: vt,
		},
		DocRep: docRep,
		DocNorm: docNorm,
		DocIDs: c.DocIDs,
		IdfWeights: c.IdfWeights,
		K: c.K,
		Vocab: c.Vocab,
		VocabList: c.VocabList,
	}, nil
}

func newDenseData(m *mat.Dense) denseData {
	if m == nil {
		return denseData{}
	}

	r, c := m.Dims()
	raw := m.RawMatrix().Data
	data := make([]float64, len(raw))
	copy(data, raw)

	return denseData{
		Rows: r,
		Cols: c,
		Data: data,
	}
}

func (d denseData) toDense() (*mat.Dense, error) {
	return mat.NewDense(d.Rows, d.Cols, d.Data), nil
}

func writeGob(path string, payload interface{}) error {
	file, _ := os.Create(path)
	defer file.Close()

	enc := gob.NewEncoder(file)
	return enc.Encode(payload)
}

func readGob(path string, target interface{}) error {
	file, _ := os.Open(path)
	defer file.Close()

	dec := gob.NewDecoder(file)
	return dec.Decode(target)
}
