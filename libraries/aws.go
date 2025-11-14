package libraries

//TODO: Implement AWS S3
//import (
//	"bytes"
//	"context"
//	"fmt"
//	"os"
//
//	"github.com/aws/aws-sdk-go-v2/aws"
//	"github.com/aws/aws-sdk-go-v2/config"
//	"github.com/aws/aws-sdk-go-v2/service/s3"
//	"github.com/h2non/bimg"
//)
//
//// S3Client wraps the AWS S3 client and config needed for uploads/deletes.
//type S3Client struct {
//	client     *s3.Client
//	bucket     string
//	region     string
//	baseFolder string
//}
//
//// NewS3Client initializes an S3Client using environment variables:
////
////	AWS_REGION
////	S3_BUCKET_NAME
////	AWS_S3_FOLDER_PROD
////	AWS_S3_FOLDER_DEV
////	NODE_ENV  (if "prod" -> uses AWS_S3_FOLDER_PROD, otherwise AWS_S3_FOLDER_DEV)
//func NewS3Client(ctx context.Context) (*S3Client, error) {
//	region := os.Getenv("AWS_REGION")
//	bucket := os.Getenv("S3_BUCKET_NAME")
//
//	if region == "" || bucket == "" {
//		return nil, fmt.Errorf("AWS_REGION and S3_BUCKET_NAME must be set")
//	}
//
//	var folder string
//	if os.Getenv("NODE_ENV") == "prod" {
//		folder = os.Getenv("AWS_S3_FOLDER_PROD")
//	} else {
//		folder = os.Getenv("AWS_S3_FOLDER_DEV")
//	}
//	if folder == "" {
//		return nil, fmt.Errorf("AWS_S3_FOLDER_PROD/AWS_S3_FOLDER_DEV must be set")
//	}
//
//	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
//	if err != nil {
//		return nil, fmt.Errorf("load AWS config: %w", err)
//	}
//
//	return &S3Client{
//		client:     s3.NewFromConfig(awsCfg),
//		bucket:     bucket,
//		region:     region,
//		baseFolder: folder,
//	}, nil
//}
//
//// UploadImageWebP converts the given image bytes to WebP (quality 80),
//// uploads it to S3 under {baseFolder}/{objectName}, and returns the public URL
//// (matching your Node.js version).
////
//// objectName should be something like "car-123-main.webp" (you decide the naming).
//func (c *S3Client) UploadImageWebP(ctx context.Context, objectName string, data []byte) (string, error) {
//	// Convert to WebP using libvips via bimg
//	webp, err := bimg.NewImage(data).Convert(bimg.WEBP)
//	if err != nil {
//		return "", fmt.Errorf("convert to webp: %w", err)
//	}
//
//	webp, err = bimg.NewImage(webp).Process(bimg.Options{Quality: 90})
//	if err != nil {
//		return "", fmt.Errorf("set webp quality: %w", err)
//	}
//
//	key := fmt.Sprintf("%s/%s", c.baseFolder, objectName)
//
//	_, err = c.client.PutObject(ctx, &s3.PutObjectInput{
//		Bucket:               aws.String(c.bucket),
//		Key:                  aws.String(key),
//		Body:                 bytes.NewReader(webp),
//		ContentType:          aws.String("image/webp"),
//		ACL:                  "private",
//		ServerSideEncryption: "AES256",
//	})
//	if err != nil {
//		return "", fmt.Errorf("put object: %w", err)
//	}
//
//	// Same URL format as your original JS snippet
//	url := fmt.Sprintf("https://s3.%s.amazonaws.com/%s/%s", c.region, c.bucket, key)
//	return url, nil
//}
//
//// DeleteImage deletes an object from S3 under {baseFolder}/{objectName}.
//func (c *S3Client) DeleteImage(ctx context.Context, objectName string) error {
//	key := fmt.Sprintf("%s/%s", c.baseFolder, objectName)
//
//	_, err := c.client.DeleteObject(ctx, &s3.DeleteObjectInput{
//		Bucket: aws.String(c.bucket),
//		Key:    aws.String(key),
//	})
//	if err != nil {
//		return fmt.Errorf("delete object: %w", err)
//	}
//	return nil
//}
