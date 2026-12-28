import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { HealthStatus } from '@/features/health/components/HealthStatus'

export function DashboardPage() {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-2">
        <PixelHeading as="h1" size="lg">
          Dashboard
        </PixelHeading>
        <p className="text-muted-foreground">Kerangka area internal Askep.</p>
      </div>
      <Card className="max-w-xl">
        <CardHeader>
          <CardTitle>Status Layanan</CardTitle>
          <CardDescription>Pemeriksaan koneksi API dari frontend.</CardDescription>
        </CardHeader>
        <CardContent>
          <HealthStatus />
        </CardContent>
      </Card>
    </div>
  )
}
