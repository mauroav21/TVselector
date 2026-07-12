#!/usr/bin/env node
import * as cdk from "aws-cdk-lib";
import { ApiStack } from "../lib/api-stack";
import { CertStack } from "../lib/cert-stack";
import { DataStack } from "../lib/data-stack";
import { WebStack } from "../lib/web-stack";

const app = new cdk.App();

// CloudFront + its ACM certificate must live in us-east-1; Lambda/DynamoDB
// are region-flexible but kept in the same region for simplicity.
const env = { account: process.env.CDK_DEFAULT_ACCOUNT, region: "us-east-1" };
const domainName = "tv.mauroav.dev";

const dataStack = new DataStack(app, "TvSelectorDataStack", { env });

const apiStack = new ApiStack(app, "TvSelectorApiStack", {
  env,
  table: dataStack.table,
});

// DNS for mauroav.dev lives on Cloudflare, not Route53 — see CertStack for
// the manual DNS-validation flow.
const certStack = new CertStack(app, "TvSelectorCertStack", { env, domainName });

const webStack = new WebStack(app, "TvSelectorWebStack", {
  env,
  domainName,
  certificate: certStack.certificate,
  apiUrl: apiStack.apiUrl,
});
webStack.addDependency(certStack);
webStack.addDependency(apiStack);
