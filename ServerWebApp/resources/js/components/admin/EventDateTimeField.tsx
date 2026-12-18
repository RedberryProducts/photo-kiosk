import { format, parseISO } from 'date-fns';
import { CalendarDays } from 'lucide-react';
import { useState } from 'react';
import { FieldError, fieldClass } from '@/components/admin/panel';
import { Button } from '@/components/ui/button';
import { Calendar } from '@/components/ui/calendar';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { cn } from '@/lib/utils';

interface Props {
    error?: string;
    id: string;
    label: string;
    value: string;
    onChange: (value: string) => void;
}

export default function EventDateTimeField({ error, id, label, value, onChange }: Props) {
    const [open, setOpen] = useState(false);
    const [date, time = ''] = value.split('T');
    const selected = date ? parseISO(date) : undefined;
    const displayValue = date && time ? format(parseISO(value), 'PP p') : 'Pick a date and time';

    return (
        <div className="grid min-w-0 content-start gap-2">
            <Label htmlFor={id} id={`${id}-label`}>
                {label}
            </Label>
            <Popover open={open} onOpenChange={setOpen}>
                <PopoverTrigger asChild>
                    <Button
                        aria-describedby={error ? `${id}-error` : undefined}
                        aria-invalid={Boolean(error)}
                        aria-labelledby={`${id}-label ${id}-value`}
                        className={cn(
                            fieldClass,
                            'w-full cursor-pointer justify-start gap-2 px-3 font-normal',
                            !(date && time) && 'text-[var(--admin-muted)]',
                        )}
                        id={id}
                        type="button"
                        variant="outline"
                    >
                        <CalendarDays aria-hidden="true" />
                        <span className="truncate" id={`${id}-value`}>
                            {displayValue}
                        </span>
                    </Button>
                </PopoverTrigger>
                <PopoverContent align="start" aria-label={`${label} date and time`} className="w-auto gap-0 p-1">
                    <Calendar
                        autoFocus
                        defaultMonth={selected}
                        mode="single"
                        onSelect={(day) => onChange(`${format(day, 'yyyy-MM-dd')}T${time}`)}
                        required
                        selected={selected}
                    />
                    <div className="flex items-end gap-2 border-t border-border p-2">
                        <div className="grid flex-1 gap-2">
                            <Label htmlFor={`${id}-time`}>Time</Label>
                            <Input
                                id={`${id}-time`}
                                onChange={(change) => onChange(`${date}T${change.target.value}`)}
                                type="time"
                                value={time}
                            />
                        </div>
                        <Button disabled={!date || !time} onClick={() => setOpen(false)} type="button">
                            Done
                        </Button>
                    </div>
                </PopoverContent>
            </Popover>
            {error && (
                <div id={`${id}-error`}>
                    <FieldError>{error}</FieldError>
                </div>
            )}
        </div>
    );
}
