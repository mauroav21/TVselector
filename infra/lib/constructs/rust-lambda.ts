import * as cdk from "aws-cdk-lib";
import * as lambda from "aws-cdk-lib/aws-lambda";
import { Construct } from "constructs";

export interface RustLambdaProps {
  /** Absolute path to the Cargo workspace root (backend-rust/). */
  workspaceDir: string;
  /** Cargo package name to build (must produce a `bootstrap` binary via cargo-lambda). */
  packageName: string;
  environment?: Record<string, string>;
  memorySize?: number;
  timeout?: cdk.Duration;
}

/**
 * Packages a Rust Lambda by running `cargo lambda build` inside the
 * `cargo-lambda` Docker image, so `cdk deploy` reproducibly builds the
 * ARM64/provided.al2023 binary regardless of whether a Rust toolchain is
 * installed on the machine running the deploy.
 */
export class RustLambda extends Construct {
  public readonly function: lambda.Function;

  constructor(scope: Construct, id: string, props: RustLambdaProps) {
    super(scope, id);

    const code = lambda.Code.fromAsset(props.workspaceDir, {
      bundling: {
        image: cdk.DockerImage.fromRegistry("ghcr.io/cargo-lambda/cargo-lambda:latest"),
        // RUSTUP_HOME/CARGO_HOME are relocated off their image defaults
        // (which live on a Docker-declared volume) into the container's
        // writable layer — otherwise rustup's toolchain sync hits "Invalid
        // cross-device link" (os error 18) when renaming between the volume
        // and its own tmp dir, on Docker Desktop for Windows (WSL2 backend).
        environment: {
          RUSTUP_HOME: "/tmp/rustup-home",
          CARGO_HOME: "/tmp/cargo-home",
        },
        command: [
          "bash",
          "-c",
          [
            "mkdir -p /tmp/rustup-home /tmp/cargo-home",
            "cd /asset-input",
            `cargo lambda build --release --arm64 -p ${props.packageName}`,
            `cp target/lambda/${props.packageName}/bootstrap /asset-output/bootstrap`,
          ].join(" && "),
        ],
        user: "root",
      },
    });

    this.function = new lambda.Function(this, "Function", {
      runtime: lambda.Runtime.PROVIDED_AL2023,
      architecture: lambda.Architecture.ARM_64,
      handler: "bootstrap",
      code,
      environment: props.environment,
      memorySize: props.memorySize ?? 256,
      timeout: props.timeout ?? cdk.Duration.seconds(10),
    });
  }
}
