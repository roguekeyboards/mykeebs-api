package repository

// MaxImageSizeBytes caps a single uploaded image at 1.5 MB. Every presigned
// PUT is signed for the declared size, so S3 rejects a body of any other
// length.
const MaxImageSizeBytes = 1536 * 1024

// MaxImageEdge is the longest side, in pixels, an uploaded image may have.
// Moderation rejects a larger image, since the presigned PUT can't check
// dimensions.
const MaxImageEdge = 2560

// MaxImagesPerItem caps the images on a keyboard, build or deskmat.
const MaxImagesPerItem = 10
