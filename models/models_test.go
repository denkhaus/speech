package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpecProcessorConfig(t *testing.T) {
	config := SpecProcessorConfig{
		NFFT:      2048,
		WinLength: 1024,
		HopLength: 512,
		NMels:     80,
		Eps:       1e-6,
		NormMean:  0.0,
		NormStd:   1.0,
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"n_fft":2048`)
	assert.Contains(t, string(data), `"n_mels":80`)

	// Test JSON deserialization
	var decoded SpecProcessorConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestEncoderConfig(t *testing.T) {
	config := EncoderConfig{
		SpecProcessor: SpecProcessorConfig{
			NFFT:      2048,
			WinLength: 1024,
			HopLength: 512,
			NMels:     80,
		},
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"spec_processor"`)

	// Test JSON deserialization
	var decoded EncoderConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestAEConfig(t *testing.T) {
	config := AEConfig{
		SampleRate:    22050,
		BaseChunkSize: 512,
		Encoder: EncoderConfig{
			SpecProcessor: SpecProcessorConfig{
				NFFT:      2048,
				WinLength: 1024,
				HopLength: 512,
				NMels:     80,
			},
		},
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"sample_rate":22050`)
	assert.Contains(t, string(data), `"base_chunk_size":512`)

	// Test JSON deserialization
	var decoded AEConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestStyleTokenLayerConfig(t *testing.T) {
	config := StyleTokenLayerConfig{
		NStyle:        10,
		StyleValueDim: 64,
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"n_style":10`)
	assert.Contains(t, string(data), `"style_value_dim":64`)

	// Test JSON deserialization
	var decoded StyleTokenLayerConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestStyleEncoderConfig(t *testing.T) {
	config := StyleEncoderConfig{
		StyleTokenLayer: StyleTokenLayerConfig{
			NStyle:        10,
			StyleValueDim: 64,
		},
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"style_token_layer"`)

	// Test JSON deserialization
	var decoded StyleEncoderConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestProjOutConfig(t *testing.T) {
	config := ProjOutConfig{
		Idim: 256,
		Odim: 192,
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"idim":256`)
	assert.Contains(t, string(data), `"odim":192`)

	// Test JSON deserialization
	var decoded ProjOutConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestTextEncoderConfig(t *testing.T) {
	config := TextEncoderConfig{
		ProjOut: ProjOutConfig{
			Idim: 256,
			Odim: 192,
		},
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"proj_out"`)

	// Test JSON deserialization
	var decoded TextEncoderConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestTTLConfig(t *testing.T) {
	config := TTLConfig{
		ChunkCompressFactor: 2,
		LatentDim:           192,
		StyleEncoder: StyleEncoderConfig{
			StyleTokenLayer: StyleTokenLayerConfig{
				NStyle:        10,
				StyleValueDim: 64,
			},
		},
		TextEncoder: TextEncoderConfig{
			ProjOut: ProjOutConfig{
				Idim: 256,
				Odim: 192,
			},
		},
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"chunk_compress_factor":2`)
	assert.Contains(t, string(data), `"latent_dim":192`)

	// Test JSON deserialization
	var decoded TTLConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestDPConfig(t *testing.T) {
	config := DPConfig{
		LatentDim:           192,
		ChunkCompressFactor: 2,
		StyleEncoder: DPStyleEncoderConfig{
			StyleTokenLayer: StyleTokenLayerConfig{
				NStyle:        10,
				StyleValueDim: 64,
			},
		},
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"latent_dim":192`)
	assert.Contains(t, string(data), `"chunk_compress_factor":2`)

	// Test JSON deserialization
	var decoded DPConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestConfig(t *testing.T) {
	config := Config{
		AE: AEConfig{
			SampleRate:    22050,
			BaseChunkSize: 512,
			Encoder: EncoderConfig{
				SpecProcessor: SpecProcessorConfig{
					NFFT:      2048,
					WinLength: 1024,
					HopLength: 512,
					NMels:     80,
				},
			},
		},
		TTL: TTLConfig{
			ChunkCompressFactor: 2,
			LatentDim:           192,
			StyleEncoder: StyleEncoderConfig{
				StyleTokenLayer: StyleTokenLayerConfig{
					NStyle:        10,
					StyleValueDim: 64,
				},
			},
		},
		DP: DPConfig{
			LatentDim:           192,
			ChunkCompressFactor: 2,
			StyleEncoder: DPStyleEncoderConfig{
				StyleTokenLayer: StyleTokenLayerConfig{
					NStyle:        10,
					StyleValueDim: 64,
				},
			},
		},
	}

	// Test JSON serialization
	data, err := json.Marshal(config)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"ae"`)
	assert.Contains(t, string(data), `"ttl"`)
	assert.Contains(t, string(data), `"dp"`)

	// Test JSON deserialization
	var decoded Config
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, config, decoded)
}

func TestVoiceStyleData(t *testing.T) {
	data := VoiceStyleData{
		StyleTTL: struct {
			Data [][][]float64 `json:"data"`
			Dims []int64       `json:"dims"`
			Type string        `json:"type"`
		}{
			Data: [][][]float64{
				{
					{1.0, 2.0, 3.0},
					{4.0, 5.0, 6.0},
				},
			},
			Dims: []int64{1, 2, 3},
			Type: "tensor",
		},
		StyleDP: struct {
			Data [][][]float64 `json:"data"`
			Dims []int64       `json:"dims"`
			Type string        `json:"type"`
		}{
			Data: [][][]float64{
				{
					{0.1, 0.2},
					{0.3, 0.4},
				},
			},
			Dims: []int64{1, 2, 2},
			Type: "tensor",
		},
	}

	// Test JSON serialization
	jsonData, err := json.Marshal(data)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"style_ttl"`)
	assert.Contains(t, string(jsonData), `"style_dp"`)
	assert.Contains(t, string(jsonData), `[[[1,2,3],[4,5,6]]]`)

	// Test JSON deserialization
	var decoded VoiceStyleData
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err)
	assert.Equal(t, data.StyleTTL.Dims, decoded.StyleTTL.Dims)
	assert.Equal(t, data.StyleDP.Dims, decoded.StyleDP.Dims)
	assert.Equal(t, data.StyleTTL.Type, decoded.StyleTTL.Type)
	assert.Equal(t, data.StyleDP.Type, decoded.StyleDP.Type)
}

func TestDefaultValues(t *testing.T) {
	// Test that zero values are reasonable
	t.Run("SpecProcessorConfig defaults", func(t *testing.T) {
		var config SpecProcessorConfig
		assert.Equal(t, 0, config.NFFT)
		assert.Equal(t, 0, config.WinLength)
		assert.Equal(t, 0, config.HopLength)
		assert.Equal(t, 0, config.NMels)
		assert.Equal(t, 0.0, config.Eps)
		assert.Equal(t, 0.0, config.NormMean)
		assert.Equal(t, 0.0, config.NormStd)
	})

	t.Run("Config defaults", func(t *testing.T) {
		var config Config
		assert.Equal(t, 0, config.AE.SampleRate)
		assert.Equal(t, 0, config.AE.BaseChunkSize)
		assert.Equal(t, 0, config.TTL.ChunkCompressFactor)
		assert.Equal(t, 0, config.TTL.LatentDim)
		assert.Equal(t, 0, config.DP.LatentDim)
		assert.Equal(t, 0, config.DP.ChunkCompressFactor)
	})
}

func TestVoiceStyleDataStructure(t *testing.T) {
	// Test the structure of VoiceStyleData matches expectations
	data := VoiceStyleData{
		StyleTTL: struct {
			Data [][][]float64 `json:"data"`
			Dims []int64       `json:"dims"`
			Type string        `json:"type"`
		}{
			Data: [][][]float64{},
			Dims: []int64{},
			Type: "",
		},
		StyleDP: struct {
			Data [][][]float64 `json:"data"`
			Dims []int64       `json:"dims"`
			Type string        `json:"type"`
		}{
			Data: [][][]float64{},
			Dims: []int64{},
			Type: "",
		},
	}

	// Should serialize without error
	_, err := json.Marshal(data)
	assert.NoError(t, err)
}

// Benchmark tests
func BenchmarkConfigSerialization(b *testing.B) {
	config := Config{
		AE: AEConfig{
			SampleRate:    22050,
			BaseChunkSize: 512,
			Encoder: EncoderConfig{
				SpecProcessor: SpecProcessorConfig{
					NFFT:      2048,
					WinLength: 1024,
					HopLength: 512,
					NMels:     80,
				},
			},
		},
		TTL: TTLConfig{
			ChunkCompressFactor: 2,
			LatentDim:           192,
			StyleEncoder: StyleEncoderConfig{
				StyleTokenLayer: StyleTokenLayerConfig{
					NStyle:        10,
					StyleValueDim: 64,
				},
			},
		},
		DP: DPConfig{
			LatentDim:           192,
			ChunkCompressFactor: 2,
			StyleEncoder: DPStyleEncoderConfig{
				StyleTokenLayer: StyleTokenLayerConfig{
					NStyle:        10,
					StyleValueDim: 64,
				},
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(config)
	}
}

func BenchmarkVoiceStyleDataSerialization(b *testing.B) {
	data := VoiceStyleData{
		StyleTTL: struct {
			Data [][][]float64 `json:"data"`
			Dims []int64       `json:"dims"`
			Type string        `json:"type"`
		}{
			Data: [][][]float64{
				{
					{1.0, 2.0, 3.0},
					{4.0, 5.0, 6.0},
				},
			},
			Dims: []int64{1, 2, 3},
			Type: "tensor",
		},
		StyleDP: struct {
			Data [][][]float64 `json:"data"`
			Dims []int64       `json:"dims"`
			Type string        `json:"type"`
		}{
			Data: [][][]float64{
				{
					{0.1, 0.2},
					{0.3, 0.4},
				},
			},
			Dims: []int64{1, 2, 2},
			Type: "tensor",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(data)
	}
}