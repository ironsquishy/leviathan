# Site hosting on AWS

`site.yml` is a CloudFormation stack for the landing + docs site:

- Private S3 bucket (encrypted, no public access), read only by CloudFront via Origin Access Control.
- CloudFront distribution: HTTPS, HTTP/2+3, compression, managed security headers, `/404.html` for missing pages.
- CloudFront Function that maps `/docs/install/` to `/docs/install/index.html`.
- IAM role that GitHub Actions assumes through OIDC. Only the `main` branch of `ironsquishy/leviathan` can use it, and it can only write to this bucket and invalidate this distribution. No access keys are stored in GitHub.

## One-time setup

You need the AWS CLI signed in to your account with admin rights for this step.

### 1. Create the stack

```sh
aws cloudformation deploy \
  --stack-name leviathan-site \
  --template-file infra/aws/site.yml \
  --capabilities CAPABILITY_IAM \
  --region us-east-1
```

If your account already has the GitHub OIDC provider (`token.actions.githubusercontent.com`), add
`--parameter-overrides CreateOidcProvider=false`.

### 2. Read the outputs

```sh
aws cloudformation describe-stacks --stack-name leviathan-site --region us-east-1 \
  --query "Stacks[0].Outputs" --output table
```

### 3. Add repo variables

GitHub → repo → Settings → Secrets and variables → Actions → **Variables** tab:

| Variable | Value |
| --- | --- |
| `AWS_DEPLOY_ROLE_ARN` | `DeployRoleArn` output |
| `AWS_SITE_BUCKET` | `BucketName` output |
| `AWS_CLOUDFRONT_ID` | `DistributionId` output |
| `AWS_REGION` | `us-east-1` (optional, the default) |

These are identifiers, not secrets. The role only trusts this repo's `main` branch.

### 4. Deploy

Push to `main` (or run the **site** workflow by hand). The site goes live at the `SiteUrl` output, a `*.cloudfront.net` address until you add a domain.

## Adding a domain later

1. Request a certificate in **ACM, region us-east-1** for the domain, and validate it with DNS.
2. Update the stack:

   ```sh
   aws cloudformation deploy --stack-name leviathan-site --template-file infra/aws/site.yml \
     --capabilities CAPABILITY_IAM --region us-east-1 \
     --parameter-overrides DomainName=leviathan.example CertificateArn=arn:aws:acm:us-east-1:...
   ```

3. Point the domain at the `CloudFrontDomain` output (Route 53 alias record, or a CNAME at your DNS host).
4. Set the `SITE_URL` repo variable / build env to `https://leviathan.example`.

## Cost

For a small docs site this should be close to free: CloudFront has a monthly free tier, S3 storage is a few MB, and a Route 53 hosted zone (if you use one) is about $0.50 a month. Check current AWS pricing before relying on it.

## Tear down

Empty the bucket first, then delete the stack:

```sh
aws s3 rm "s3://<BucketName>" --recursive
aws cloudformation delete-stack --stack-name leviathan-site --region us-east-1
```
